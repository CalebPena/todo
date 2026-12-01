package todo

import (
	"database/sql"
	"errors"
	"todo/auth"
)

type CompletionSnapshot struct {
	Recurring      bool `json:"recurring"`
	OccurrenceDone bool `json:"occurrenceDone"`
	ParentID       *int `json:"parentId"`
	ValueRank      *int `json:"valueRank"`
	TimeRank       *int `json:"timeRank"`
}

var ErrCompletionChanged = errors.New("The task has changed since completion; reload before undoing")

func CaptureCompletion(tx *sql.Tx, user auth.User, id int) (CompletionSnapshot, error) {
	var state CompletionSnapshot
	err := tx.QueryRow("SELECT recurring,occurrence_done,parent_id,value_rank,time_rank FROM todos WHERE id=$1 AND user_id=$2 FOR UPDATE", id, user.Id).Scan(&state.Recurring, &state.OccurrenceDone, &state.ParentID, &state.ValueRank, &state.TimeRank)
	return state, err
}

func UndoNotificationCompletion(tx *sql.Tx, user auth.User, id int, state CompletionSnapshot) error {
	task, err := scanTodo(tx.QueryRow("SELECT "+todoColumns+" FROM todos WHERE id=$1 AND user_id=$2 FOR UPDATE", id, user.Id))
	if err != nil {
		return err
	}
	sameParent := task.ParentId == nil && state.ParentID == nil || task.ParentId != nil && state.ParentID != nil && *task.ParentId == *state.ParentID
	if task.Recurring != state.Recurring || !sameParent || (task.Recurring && !task.OccurrenceDone) || (!task.Recurring && !task.Completed) {
		return ErrCompletionChanged
	}
	if task.Recurring {
		_, err = tx.Exec("UPDATE todos SET occurrence_done=$2 WHERE id=$1", id, state.OccurrenceDone)
		return err
	}
	if _, err := tx.Exec("UPDATE todos SET completed=FALSE,value_rank=NULL,time_rank=NULL WHERE id=$1", id); err != nil {
		return err
	}
	if state.ValueRank != nil && state.TimeRank != nil {
		var count int
		if err := tx.QueryRow("SELECT COUNT(*) FROM todos WHERE user_id=$1 AND parent_id IS NOT DISTINCT FROM $2 AND NOT completed AND value_rank IS NOT NULL AND id<>$3", user.Id, task.ParentId, id).Scan(&count); err != nil {
			return err
		}
		valuePosition, timePosition := min(*state.ValueRank, count+1), min(*state.TimeRank, count+1)
		valueRank, err := placeRank(tx, user, task, "value_rank", rankPlacement{Position: &valuePosition})
		if err != nil {
			return err
		}
		timeRank, err := placeRank(tx, user, task, "time_rank", rankPlacement{Position: &timePosition})
		if err != nil {
			return err
		}
		if _, err := tx.Exec("UPDATE todos SET value_rank=$2,time_rank=$3 WHERE id=$1", id, valueRank, timeRank); err != nil {
			return err
		}
	}
	return compactRanks(tx, user, task.ParentId)
}
