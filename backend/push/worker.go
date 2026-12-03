package push

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"
	"time"
	"todo/reminder"

	webpush "github.com/SherClockHolmes/webpush-go"
)

func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		if err := s.schedule(ctx); err != nil {
			log.Printf("Push scheduler: %v", err)
		}
		for i := 0; i < 20; i++ {
			found, err := s.deliver(ctx)
			if err != nil {
				log.Printf("Push delivery: %v", err)
				break
			}
			if !found {
				break
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Service) schedule(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT r.id,r.todo_id,t.user_id,r.settings,r.next_fire_at,r.schedule_initialized
		FROM reminders r JOIN todos t ON t.id=r.todo_id
		WHERE NOT t.completed AND (NOT r.schedule_initialized OR r.next_fire_at<=NOW())
		ORDER BY r.next_fire_at NULLS FIRST LIMIT 100 FOR UPDATE OF r SKIP LOCKED`)
	if err != nil {
		return err
	}
	type due struct {
		id             string
		taskID, userID int
		settings       json.RawMessage
		next           sql.NullTime
		initialized    bool
	}
	items := []due{}
	for rows.Next() {
		var item due
		if err := rows.Scan(&item.id, &item.taskID, &item.userID, &item.settings, &item.next, &item.initialized); err != nil {
			rows.Close()
			return err
		}
		items = append(items, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	now := time.Now()
	for _, item := range items {
		var r reminder.Reminder
		if err := json.Unmarshal(item.settings, &r); err != nil {
			return err
		}
		var next *time.Time
		if !item.initialized {
			next, err = reminder.FirstFire(r, now)
			if err != nil {
				return err
			}
		} else if item.next.Valid {
			next = &item.next.Time
		}
		if next != nil && !next.After(now) {
			id, err := reminder.NewID()
			if err != nil {
				return err
			}
			token, err := actionToken()
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO push_events (id,user_id,todo_id,reminder_id,due_at,action_token,reset_pending) VALUES ($1,$2,$3,$4,$5,$6,$7)", id, item.userID, item.taskID, item.id, now, token, r.Repeat != "none"); err != nil {
				return err
			}
			next, err = reminder.NextFire(r, now)
			if err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, "UPDATE reminders SET next_fire_at=$2,schedule_initialized=TRUE WHERE id=$1", item.id, next); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM push_events e WHERE e.action_used AND e.due_at<NOW()-INTERVAL '7 days'
		AND (e.undo_expires_at IS NULL OR e.undo_expires_at<NOW())
		AND NOT EXISTS(SELECT 1 FROM push_events active WHERE active.todo_id=e.todo_id AND active.undo_expires_at>NOW())`); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) deliver(ctx context.Context) (bool, error) {
	var id, token, name string
	var taskID, userID, attempts int
	err := s.db.QueryRowContext(ctx, `UPDATE push_events SET lease_until=NOW()+INTERVAL '10 minutes',attempts=attempts+1,received_at=COALESCE(received_at,NOW())
		WHERE id=(SELECT e.id FROM push_events e JOIN todos t ON t.id=e.todo_id
		WHERE e.finished_at IS NULL AND NOT e.action_used AND NOT t.completed AND e.due_at<=NOW() AND e.retry_at<=NOW()
		AND NOT (t.recurring AND t.occurrence_done AND NOT e.reset_pending)
		AND e.due_at>NOW()-INTERVAL '1 day' AND e.attempts<8 AND (e.lease_until IS NULL OR e.lease_until<NOW())
		ORDER BY e.due_at LIMIT 1 FOR UPDATE OF e SKIP LOCKED)
		RETURNING id,action_token,todo_id,user_id,attempts`).Scan(&id, &token, &taskID, &userID, &attempts)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	// Reset a new recurring occurrence only once, before delivery (including when no devices are subscribed).
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return true, err
	}
	defer tx.Rollback()
	if err := tx.QueryRowContext(ctx, "SELECT id FROM users WHERE id=$1 FOR UPDATE", userID).Scan(&userID); err != nil {
		return true, err
	}
	var reset bool
	if err := tx.QueryRowContext(ctx, "SELECT reset_pending FROM push_events WHERE id=$1 FOR UPDATE", id).Scan(&reset); err != nil {
		return true, err
	}
	if reset {
		if _, err := tx.ExecContext(ctx, "UPDATE push_events SET undo_state=NULL,undo_token=NULL,undo_expires_at=NULL WHERE todo_id=$1", taskID); err != nil {
			return true, err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE todos SET occurrence_done=FALSE WHERE id=$1 AND recurring", taskID); err != nil {
			return true, err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE push_events SET reset_pending=FALSE WHERE id=$1", id); err != nil {
			return true, err
		}
	}
	if err := tx.Commit(); err != nil {
		return true, err
	}
	var recurring, occurrenceDone bool
	var parentName sql.NullString
	if err := s.db.QueryRowContext(ctx, `SELECT t.name,p.name,t.recurring,t.occurrence_done FROM todos t
		LEFT JOIN todos p ON p.id=t.parent_id AND p.user_id=t.user_id
		WHERE t.id=$1 AND t.user_id=$2 AND NOT t.completed`, taskID, userID).Scan(&name, &parentName, &recurring, &occurrenceDone); err != nil {
		return true, err
	}
	if recurring && occurrenceDone {
		return true, nil
	}
	minutes, err := s.snoozeMinutes(ctx, userID)
	if err != nil {
		return true, err
	}
	rows, err := s.db.QueryContext(ctx, "SELECT s.id,s.endpoint,s.p256dh,s.auth FROM push_subscriptions s JOIN push_events e ON e.id=$2 WHERE s.user_id=$1 AND NOT s.id=ANY(e.delivered) ORDER BY s.id LIMIT 20", userID, id)
	if err != nil {
		return true, err
	}
	type target struct {
		id           int64
		subscription webpush.Subscription
	}
	targets := []target{}
	for rows.Next() {
		var t target
		if err := rows.Scan(&t.id, &t.subscription.Endpoint, &t.subscription.Keys.P256dh, &t.subscription.Keys.Auth); err != nil {
			rows.Close()
			return true, err
		}
		targets = append(targets, t)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return true, err
	}
	// Keep the encrypted payload below Web Push's record-size limit, even for multibyte titles.
	name = string([]rune(name)[:min(len([]rune(name)), 255)])
	title := "Todos"
	if parentName.Valid {
		title = parentName.String
	}
	title = string([]rune(title)[:min(len([]rune(title)), 255)])
	payload := map[string]any{"title": title, "body": name, "taskId": taskID, "eventId": id, "token": token, "snoozeMinutes": minutes, "recurring": recurring}
	message, err := json.Marshal(payload)
	if err != nil {
		return true, err
	}
	for _, t := range targets {
		if !validEndpoint(t.subscription.Endpoint) {
			continue
		}
		response, err := webpush.SendNotificationWithContext(ctx, message, &t.subscription, &webpush.Options{HTTPClient: s.client, Subscriber: s.contact, VAPIDPublicKey: s.publicKey, VAPIDPrivateKey: s.privateKey, TTL: 86400, Urgency: webpush.UrgencyHigh, Topic: strings.ReplaceAll(id, "-", "")})
		if err != nil {
			log.Printf("Push event %s transport failure", id)
			continue
		}
		io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
		response.Body.Close()
		if response.StatusCode == 404 || response.StatusCode == 410 {
			if _, err := s.db.ExecContext(ctx, "DELETE FROM push_subscriptions WHERE id=$1", t.id); err != nil {
				return true, err
			}
		} else if response.StatusCode >= 200 && response.StatusCode < 300 {
			if _, err := s.db.ExecContext(ctx, "UPDATE push_events SET delivered=array_append(delivered,$2::bigint) WHERE id=$1", id, t.id); err != nil {
				return true, err
			}
		} else {
			log.Printf("Push event %s returned HTTP %s", id, strconv.Itoa(response.StatusCode))
		}
	}
	delay := min(1<<attempts, 30)
	_, err = s.db.ExecContext(ctx, `UPDATE push_events SET lease_until=NULL,retry_at=NOW()+$2*INTERVAL '1 minute',
		finished_at=CASE WHEN NOT EXISTS (SELECT 1 FROM push_subscriptions s WHERE s.user_id=push_events.user_id AND NOT s.id=ANY(push_events.delivered)) THEN NOW() ELSE NULL END WHERE id=$1`, id, delay)
	if err != nil {
		return true, fmt.Errorf("finish event: %w", err)
	}
	return true, nil
}
