package push

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"todo/auth"
	"todo/requests"
	"todo/todo"

	"github.com/gin-gonic/gin"
)

type completionUndo struct {
	Task     todo.CompletionSnapshot `json:"task"`
	EventIDs []string                `json:"eventIds"`
}

func captureUndo(tx *sql.Tx, userID, taskID int) (completionUndo, error) {
	state, err := todo.CaptureCompletion(tx, auth.User{Id: userID}, taskID)
	if err != nil {
		return completionUndo{}, err
	}
	rows, err := tx.Query("SELECT id FROM push_events WHERE todo_id=$1 AND NOT action_used FOR UPDATE", taskID)
	if err != nil {
		return completionUndo{}, err
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return completionUndo{}, err
		}
		ids = append(ids, id)
	}
	return completionUndo{Task: state, EventIDs: ids}, rows.Err()
}

func (s *Service) undoNotification(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2048)
	var input struct {
		UndoToken string `json:"undoToken"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || !eventIDPattern.MatchString(c.Param("id")) || !eventIDPattern.MatchString(input.UndoToken) {
		c.JSON(400, requests.ErrorResponseWrapper("Invalid undo request"))
		return
	}
	ctx := c.Request.Context()
	user := auth.GetUser(c)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		requests.InternalError(c, err)
		return
	}
	defer tx.Rollback()
	var userID int
	if err := tx.QueryRowContext(ctx, "SELECT id FROM users WHERE id=$1 FOR UPDATE", user.Id).Scan(&userID); err != nil {
		requests.InternalError(c, err)
		return
	}
	var raw []byte
	var taskID int
	err = tx.QueryRowContext(ctx, "SELECT undo_state,todo_id FROM push_events WHERE id=$1 AND user_id=$2 AND undo_token=$3 AND undo_expires_at>NOW() AND undo_state IS NOT NULL FOR UPDATE", c.Param("id"), user.Id, input.UndoToken).Scan(&raw, &taskID)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(409, requests.ErrorResponseWrapper("This completion can no longer be undone. Reload to see the current task."))
		return
	}
	if err != nil {
		requests.InternalError(c, err)
		return
	}
	var state completionUndo
	if err := json.Unmarshal(raw, &state); err != nil {
		requests.InternalError(c, err)
		return
	}
	if err := todo.UndoNotificationCompletion(tx, user, taskID, state.Task); err != nil {
		if errors.Is(err, todo.ErrCompletionChanged) {
			c.JSON(409, requests.ErrorResponseWrapper(err.Error()))
		} else {
			requests.InternalError(c, err)
		}
		return
	}
	for _, id := range state.EventIDs {
		if _, err := tx.ExecContext(ctx, "UPDATE push_events SET action_used=FALSE WHERE id=$1 AND user_id=$2 AND todo_id=$3", id, user.Id, taskID); err != nil {
			requests.InternalError(c, err)
			return
		}
	}
	if _, err := tx.ExecContext(ctx, "UPDATE push_events SET undo_state=NULL,undo_token=NULL,undo_expires_at=NULL WHERE todo_id=$1", taskID); err != nil {
		requests.InternalError(c, err)
		return
	}
	if err := tx.Commit(); err != nil {
		requests.InternalError(c, err)
		return
	}
	c.JSON(200, requests.ResponseWrapper(gin.H{"taskId": taskID, "action": "undo", "recurring": state.Task.Recurring}))
}
