package push

import (
	"crypto/ecdh"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"todo/auth"
	"todo/reminder"
	"todo/requests"
	"todo/todo"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/gin-gonic/gin"
)

func (s *Service) Routes(group *gin.RouterGroup) {
	group.GET("/settings", s.settings)
	group.PUT("/settings", s.saveSettings)
	group.POST("/subscriptions", s.subscribe)
	group.DELETE("/subscriptions", s.unsubscribe)
	group.GET("/notifications", s.notifications)
	group.GET("/notifications/count", s.notificationCount)
	group.POST("/notifications/:id/actions", s.notificationAction)
	group.POST("/notifications/:id/undo", s.undoNotification)
}

func (s *Service) settings(c *gin.Context) {
	minutes, err := s.snoozeMinutes(c.Request.Context(), auth.GetUser(c).Id)
	if err != nil {
		requests.InternalError(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(200, requests.ResponseWrapper(gin.H{"publicKey": s.publicKey, "snoozeMinutes": minutes}))
}

func (s *Service) saveSettings(c *gin.Context) {
	var input struct {
		SnoozeMinutes int `json:"snoozeMinutes"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || input.SnoozeMinutes < 1 || input.SnoozeMinutes > 10080 {
		c.JSON(400, requests.ErrorResponseWrapper("Snooze must be between 1 and 10080 minutes"))
		return
	}
	_, err := s.db.ExecContext(c.Request.Context(), "INSERT INTO push_preferences (user_id,snooze_minutes) VALUES ($1,$2) ON CONFLICT (user_id) DO UPDATE SET snooze_minutes=EXCLUDED.snooze_minutes", auth.GetUser(c).Id, input.SnoozeMinutes)
	if err != nil {
		requests.InternalError(c, err)
		return
	}
	c.JSON(200, requests.ResponseWrapper(gin.H{"snoozeMinutes": input.SnoozeMinutes}))
}

func validEndpoint(endpoint string) bool {
	u, err := url.Parse(endpoint)
	if err != nil || len(endpoint) > 4096 || u.Scheme != "https" || u.User != nil || u.Fragment != "" || (u.Port() != "" && u.Port() != "443") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	for _, domain := range []string{"fcm.googleapis.com", "push.services.mozilla.com", "web.push.apple.com", "notify.windows.com"} {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return true
		}
	}
	return false
}

func (s *Service) subscribe(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
	var subscription webpush.Subscription
	if err := c.ShouldBindJSON(&subscription); err != nil || !validEndpoint(subscription.Endpoint) {
		c.JSON(400, requests.ErrorResponseWrapper("Invalid push subscription endpoint"))
		return
	}
	key, err := base64.RawURLEncoding.DecodeString(subscription.Keys.P256dh)
	if err != nil {
		c.JSON(400, requests.ErrorResponseWrapper("Invalid push key"))
		return
	}
	if _, err := ecdh.P256().NewPublicKey(key); err != nil {
		c.JSON(400, requests.ErrorResponseWrapper("Invalid push key"))
		return
	}
	secret, err := base64.RawURLEncoding.DecodeString(subscription.Keys.Auth)
	if err != nil || len(secret) != 16 {
		c.JSON(400, requests.ErrorResponseWrapper("Invalid push secret"))
		return
	}
	_, err = s.db.ExecContext(c.Request.Context(), "INSERT INTO push_subscriptions (user_id,endpoint,p256dh,auth) VALUES ($1,$2,$3,$4) ON CONFLICT (endpoint) DO UPDATE SET user_id=EXCLUDED.user_id,p256dh=EXCLUDED.p256dh,auth=EXCLUDED.auth", auth.GetUser(c).Id, subscription.Endpoint, subscription.Keys.P256dh, subscription.Keys.Auth)
	if err != nil {
		requests.InternalError(c, err)
		return
	}
	c.JSON(200, requests.ResponseWrapper(gin.H{}))
}

func (s *Service) unsubscribe(c *gin.Context) {
	var input struct {
		Endpoint string `json:"endpoint"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		requests.InvalidJson(c)
		return
	}
	_, err := s.db.ExecContext(c.Request.Context(), "DELETE FROM push_subscriptions WHERE user_id=$1 AND endpoint=$2", auth.GetUser(c).Id, input.Endpoint)
	if err != nil {
		requests.InternalError(c, err)
		return
	}
	c.JSON(200, requests.ResponseWrapper(gin.H{}))
}

// Notification actions use a short-lived capability scoped to one event, not a login token.
func (s *Service) Action(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2048)
	var input struct {
		Token  string `json:"token"`
		Action string `json:"action"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || len(input.Token) != 43 || (input.Action != "snooze" && input.Action != "complete") {
		c.JSON(400, requests.ErrorResponseWrapper("Invalid notification action"))
		return
	}
	s.handleAction(c, input.Token, input.Action, nil)
}

func (s *Service) handleAction(c *gin.Context, token, action string, accountID *int) {
	ctx := c.Request.Context()
	var userID int
	err := s.db.QueryRowContext(ctx, `SELECT user_id FROM push_events WHERE action_token=$1
		AND ($2::int IS NULL OR user_id=$2) AND ($2::int IS NOT NULL OR due_at>NOW()-INTERVAL '7 days')`, token, accountID).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(410, requests.ErrorResponseWrapper("This notification has expired"))
		return
	}
	if err != nil {
		requests.InternalError(c, err)
		return
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		requests.InternalError(c, err)
		return
	}
	defer tx.Rollback()
	// Use the same per-user lock order as task completion and ranking edits.
	if err := tx.QueryRowContext(ctx, "SELECT id FROM users WHERE id=$1 FOR UPDATE", userID).Scan(&userID); err != nil {
		requests.InternalError(c, err)
		return
	}
	var eventID, reminderID string
	var taskID int
	var used bool
	err = tx.QueryRowContext(ctx, `SELECT id,todo_id,reminder_id,action_used FROM push_events WHERE action_token=$1
		AND user_id=$2 AND ($3 OR due_at>NOW()-INTERVAL '7 days') FOR UPDATE`, token, userID, accountID != nil).Scan(&eventID, &taskID, &reminderID, &used)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(410, requests.ErrorResponseWrapper("This notification has expired"))
		return
	}
	if err != nil {
		requests.InternalError(c, err)
		return
	}
	var undoToken *string
	if !used {
		if action == "complete" {
			var state completionUndo
			if accountID != nil {
				state, err = captureUndo(tx, userID, taskID)
				if err != nil {
					requests.InternalError(c, err)
					return
				}
			}
			err = todo.CompleteFromNotification(tx, auth.User{Id: userID}, taskID)
			if err == nil && accountID != nil {
				var id string
				id, err = reminder.NewID()
				if err == nil {
					var raw []byte
					raw, err = json.Marshal(state)
					if err == nil {
						_, err = tx.ExecContext(ctx, "UPDATE push_events SET undo_state=$2,undo_token=$3,undo_expires_at=NOW()+INTERVAL '1 day' WHERE id=$1", eventID, string(raw), id)
					}
				}
				if err == nil {
					undoToken = &id
				}
			}
		} else {
			var completed bool
			err = tx.QueryRowContext(ctx, "SELECT completed OR (recurring AND occurrence_done) FROM todos WHERE id=$1 AND user_id=$2 FOR UPDATE", taskID, userID).Scan(&completed)
			if err == nil && !completed {
				var minutes int
				err = tx.QueryRowContext(ctx, "SELECT COALESCE((SELECT snooze_minutes FROM push_preferences WHERE user_id=$1),10)", userID).Scan(&minutes)
				if err == nil {
					var id, token string
					id, err = reminder.NewID()
					if err == nil {
						token, err = actionToken()
					}
					if err == nil {
						_, err = tx.ExecContext(ctx, "INSERT INTO push_events (id,user_id,todo_id,reminder_id,due_at,action_token) VALUES ($1,$2,$3,$4,NOW()+$5*INTERVAL '1 minute',$6)", id, userID, taskID, reminderID, minutes, token)
					}
				}
			}
		}
		if err == nil {
			if action == "snooze" && accountID != nil {
				_, err = tx.ExecContext(ctx, "UPDATE push_events SET action_used=TRUE WHERE todo_id=$1 AND user_id=$2 AND due_at<=NOW() AND NOT action_used", taskID, userID)
			} else {
				_, err = tx.ExecContext(ctx, "UPDATE push_events SET action_used=TRUE WHERE id=$1", eventID)
			}
		}
		if err != nil {
			requests.InternalError(c, err)
			return
		}
	}
	var recurring bool
	if err := tx.QueryRowContext(ctx, "SELECT recurring FROM todos WHERE id=$1 AND user_id=$2", taskID, userID).Scan(&recurring); err != nil {
		requests.InternalError(c, err)
		return
	}
	if err := tx.Commit(); err != nil {
		requests.InternalError(c, err)
		return
	}
	c.JSON(200, requests.ResponseWrapper(gin.H{"taskId": taskID, "action": action, "recurring": recurring, "undoToken": undoToken}))
}
