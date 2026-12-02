package push

import (
	"database/sql"
	"errors"
	"net/http"
	"regexp"
	"time"
	"todo/auth"
	"todo/requests"

	"github.com/gin-gonic/gin"
)

type inboxNotification struct {
	ID          string    `json:"id"`
	TaskID      int       `json:"taskId"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	ParentID    *int      `json:"parentId"`
	ParentName  *string   `json:"parentName"`
	Recurring   bool      `json:"recurring"`
	ReceivedAt  time.Time `json:"receivedAt"`
}

const inboxQuery = `FROM push_events e JOIN todos t ON t.id=e.todo_id AND t.user_id=e.user_id
	LEFT JOIN todos p ON p.id=t.parent_id AND p.user_id=t.user_id
	WHERE e.user_id=$1 AND e.due_at<=NOW() AND NOT e.action_used AND NOT t.completed
	AND NOT(t.recurring AND t.occurrence_done)`

func (s *Service) notificationCount(c *gin.Context) {
	var count int
	if err := s.db.QueryRowContext(c.Request.Context(), "SELECT COUNT(DISTINCT t.id) "+inboxQuery, auth.GetUser(c).Id).Scan(&count); err != nil {
		requests.InternalError(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(200, requests.ResponseWrapper(gin.H{"count": count}))
}

func (s *Service) notifications(c *gin.Context) {
	userID := auth.GetUser(c).Id
	rows, err := s.db.QueryContext(c.Request.Context(), `SELECT id,task_id,name,description,parent_id,parent_name,recurring,received_at FROM (
		SELECT DISTINCT ON (t.id) e.id,t.id AS task_id,t.name,t.description,t.parent_id,p.name AS parent_name,t.recurring,COALESCE(e.received_at,e.due_at) AS received_at
		`+inboxQuery+` ORDER BY t.id,COALESCE(e.received_at,e.due_at),e.id
		) notifications ORDER BY received_at,id`, userID)
	if err != nil {
		requests.InternalError(c, err)
		return
	}
	defer rows.Close()
	items := []inboxNotification{}
	for rows.Next() {
		var item inboxNotification
		if err := rows.Scan(&item.ID, &item.TaskID, &item.Name, &item.Description, &item.ParentID, &item.ParentName, &item.Recurring, &item.ReceivedAt); err != nil {
			requests.InternalError(c, err)
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		requests.InternalError(c, err)
		return
	}
	minutes, err := s.snoozeMinutes(c.Request.Context(), userID)
	if err != nil {
		requests.InternalError(c, err)
		return
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(200, requests.ResponseWrapper(gin.H{"notifications": items, "snoozeMinutes": minutes}))
}

var eventIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func (s *Service) notificationAction(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2048)
	var input struct {
		Action string `json:"action"`
	}
	if !eventIDPattern.MatchString(c.Param("id")) {
		c.JSON(400, requests.ErrorResponseWrapper("Invalid notification ID"))
		return
	}
	if err := c.ShouldBindJSON(&input); err != nil || (input.Action != "complete" && input.Action != "snooze") {
		c.JSON(400, requests.ErrorResponseWrapper("Choose complete or snooze"))
		return
	}
	userID := auth.GetUser(c).Id
	var token string
	err := s.db.QueryRowContext(c.Request.Context(), "SELECT action_token FROM push_events WHERE id=$1 AND user_id=$2 AND due_at<=NOW()", c.Param("id"), userID).Scan(&token)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(404, requests.ErrorResponseWrapper("Notification not found"))
		return
	}
	if err != nil {
		requests.InternalError(c, err)
		return
	}
	s.handleAction(c, token, input.Action, &userID)
}
