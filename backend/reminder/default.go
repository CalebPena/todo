package reminder

import (
	"context"
	"database/sql"
	"todo/auth"
	"todo/database"
	"todo/requests"

	"github.com/gin-gonic/gin"
)

func DefaultQuicksetID(ctx context.Context, db *sql.DB, user auth.User) (*string, error) {
	var id *string
	err := db.QueryRowContext(ctx, "SELECT default_quickset_id::text FROM users WHERE id=$1", user.Id).Scan(&id)
	return id, err
}

func defaultHandler(c *gin.Context) {
	var input struct {
		QuicksetID *string `json:"quicksetId"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		requests.InvalidJson(c)
		return
	}
	if input.QuicksetID != nil && !uuid.MatchString(*input.QuicksetID) {
		httpError(c, ValidationError("Choose a valid preset"))
		return
	}
	result, err := database.GetDb(c).ExecContext(c.Request.Context(), `UPDATE users SET default_quickset_id=$2 WHERE id=$1
		AND ($2::uuid IS NULL OR EXISTS(SELECT 1 FROM reminder_quicksets WHERE id=$2 AND user_id=$1))`, auth.GetUser(c).Id, input.QuicksetID)
	if err != nil {
		httpError(c, err)
		return
	}
	n, err := result.RowsAffected()
	if err != nil {
		httpError(c, err)
		return
	}
	if n == 0 {
		httpError(c, ValidationError("Preset not found"))
		return
	}
	c.JSON(200, requests.ResponseWrapper(gin.H{"defaultQuicksetId": input.QuicksetID}))
}
