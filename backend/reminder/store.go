package reminder

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
	"todo/auth"
)

type ValidationError string

func (e ValidationError) Error() string { return string(e) }

var ErrConflict = errors.New("This ID already exists")

type Store struct {
	db     *sql.DB
	owner  int
	userID int
	table  string
	column string
	task   bool
}

func Open(ctx context.Context, db *sql.DB, user auth.User, taskID *int) (*Store, error) {
	s := &Store{db: db, owner: user.Id, userID: user.Id, table: "reminder_quicksets", column: "user_id"}
	if taskID == nil {
		return s, nil
	}
	if *taskID < 1 || *taskID > 2147483647 {
		return nil, ValidationError("Invalid task ID")
	}
	var exists bool
	if err := db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM todos WHERE id=$1 AND user_id=$2)", *taskID, user.Id).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, sql.ErrNoRows
	}
	s.owner, s.table, s.column, s.task = *taskID, "reminders", "todo_id", true
	return s, nil
}

func (s *Store) List(ctx context.Context) ([]json.RawMessage, error) {
	order := "created_at,id"
	if !s.task {
		order = "CASE WHEN id=(SELECT default_quickset_id FROM users WHERE id=$1) THEN 0 ELSE 1 END,created_at,id"
	}
	rows, err := s.db.QueryContext(ctx, "SELECT settings FROM "+s.table+" WHERE "+s.column+"=$1 ORDER BY "+order, s.owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []json.RawMessage{}
	for rows.Next() {
		var item json.RawMessage
		if err := rows.Scan(&item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) Get(ctx context.Context, id string) (json.RawMessage, error) {
	if !uuid.MatchString(id) {
		return nil, ValidationError("Invalid ID")
	}
	var item json.RawMessage
	err := s.db.QueryRowContext(ctx, "SELECT settings FROM "+s.table+" WHERE "+s.column+"=$1 AND id=$2", s.owner, id).Scan(&item)
	return item, err
}

func (s *Store) Save(ctx context.Context, raw json.RawMessage, id string, create bool) error {
	validate := validateQuickset
	if s.task {
		validate = validateReminder
	}
	bodyID, err := validate(raw)
	if err != nil {
		return ValidationError(err.Error())
	}
	if !create && id != bodyID {
		return ValidationError("ID does not match")
	}
	if !s.task {
		defaultID, err := DefaultQuicksetID(ctx, s.db, auth.User{Id: s.userID})
		if err != nil {
			return err
		}
		if defaultID != nil && bodyID == *defaultID {
			var q Quickset
			if err := json.Unmarshal(raw, &q); err != nil {
				return err
			}
			if q.Name != "Default" {
				return ValidationError("The Default quickset cannot be renamed")
			}
		}
	}
	var result sql.Result
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if s.task {
		var userID int
		if err := tx.QueryRowContext(ctx, "SELECT id FROM users WHERE id=$1 FOR UPDATE", s.userID).Scan(&userID); err != nil {
			return err
		}
	}
	var next *time.Time
	if s.task {
		var r Reminder
		if err := json.Unmarshal(raw, &r); err != nil {
			return err
		}
		next, err = FirstFire(r, time.Now())
		if err != nil {
			return err
		}
	}
	if create {
		if s.task {
			result, err = tx.ExecContext(ctx, "INSERT INTO reminders (id, todo_id, settings, next_fire_at, schedule_initialized) VALUES ($1,$2,$3,$4,TRUE) ON CONFLICT (id) DO NOTHING", bodyID, s.owner, string(raw), next)
		} else {
			result, err = tx.ExecContext(ctx, "INSERT INTO "+s.table+" (id, "+s.column+", settings) VALUES ($1,$2,$3) ON CONFLICT (id) DO NOTHING", bodyID, s.owner, string(raw))
		}
	} else {
		if s.task {
			result, err = tx.ExecContext(ctx, "UPDATE reminders SET settings=$3,next_fire_at=$4,schedule_initialized=TRUE WHERE todo_id=$1 AND id=$2", s.owner, bodyID, string(raw), next)
		} else {
			result, err = tx.ExecContext(ctx, "UPDATE "+s.table+" SET settings=$3 WHERE "+s.column+"=$1 AND id=$2", s.owner, bodyID, string(raw))
		}
	}
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		if create {
			return ErrConflict
		}
		return sql.ErrNoRows
	}
	if s.task && !create {
		if _, err := tx.ExecContext(ctx, "DELETE FROM push_events WHERE reminder_id=$1", bodyID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) Delete(ctx context.Context, id string) error {
	if !uuid.MatchString(id) {
		return ValidationError("Invalid ID")
	}
	if !s.task {
		defaultID, err := DefaultQuicksetID(ctx, s.db, auth.User{Id: s.userID})
		if err != nil {
			return err
		}
		if defaultID != nil && id == *defaultID {
			return ValidationError("The Default quickset cannot be deleted")
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if s.task {
		var userID int
		if err := tx.QueryRowContext(ctx, "SELECT id FROM users WHERE id=$1 FOR UPDATE", s.userID).Scan(&userID); err != nil {
			return err
		}
	}
	result, err := tx.ExecContext(ctx, "DELETE FROM "+s.table+" WHERE "+s.column+"=$1 AND id=$2", s.owner, id)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return tx.Commit()
}

func DefaultQuicksetID(ctx context.Context, db *sql.DB, user auth.User) (*string, error) {
	// Use the canonical UUID representation shared by quickset payloads.
	var id *string
	err := db.QueryRowContext(ctx, "SELECT default_quickset_id::text FROM users WHERE id=$1", user.Id).Scan(&id)
	return id, err
}
