package todo

import (
	"encoding/json"
	"time"
	"todo/auth"
	"todo/database"
	"todo/reminder"
	"todo/requests"

	"github.com/gin-gonic/gin"
)

type calendarTask struct {
	ID             int       `json:"id"`
	Name           string    `json:"name"`
	At             time.Time `json:"at"`
	Completed      bool      `json:"completed"`
	Recurring      bool      `json:"recurring"`
	OccurrenceDone bool      `json:"occurrenceDone"`
}

type calendarDay struct {
	Date           string         `json:"date"`
	Created        int            `json:"created"`
	Completed      int            `json:"completed"`
	Net            int            `json:"net"`
	Reminders      int            `json:"reminders"`
	CreatedTasks   []calendarTask `json:"createdTasks"`
	ClosedTasks    []calendarTask `json:"closedTasks"`
	ScheduledTasks []calendarTask `json:"scheduledTasks"`
}

func calendarHandler(c *gin.Context) {
	location, err := time.LoadLocation(c.DefaultQuery("timezone", "UTC"))
	if err != nil {
		c.JSON(400, requests.ErrorResponseWrapper("Choose a valid timezone"))
		return
	}
	month, err := time.ParseInLocation("2006-01", c.DefaultQuery("month", time.Now().In(location).Format("2006-01")), location)
	if err != nil || month.Year() < 1900 || month.Year() > 9998 {
		c.JSON(400, requests.ErrorResponseWrapper("Choose a valid month"))
		return
	}
	start := month.AddDate(0, 0, -int(month.Weekday()))
	end := start.AddDate(0, 0, 42)
	days := make([]calendarDay, 42)
	positions := map[string]int{}
	for i := range days {
		days[i].Date = start.AddDate(0, 0, i).Format("2006-01-02")
		days[i].CreatedTasks = []calendarTask{}
		days[i].ClosedTasks = []calendarTask{}
		days[i].ScheduledTasks = []calendarTask{}
		positions[days[i].Date] = i
	}
	db := database.GetDb(c)
	userID := auth.GetUser(c).Id
	rows, err := db.QueryContext(c.Request.Context(), `SELECT kind,id,name,stamp,completed,recurring,occurrence_done FROM (
		SELECT 'created' AS kind,id,name,created_at AT TIME ZONE 'UTC' AS stamp,completed,recurring,occurrence_done FROM todos WHERE user_id=$1 AND NOT recurring
		UNION ALL SELECT 'completed',id,name,completed_at,completed,recurring,occurrence_done FROM todos WHERE user_id=$1 AND NOT recurring AND completed
	) events WHERE stamp >= $2 AND stamp < $3 ORDER BY stamp,id`, userID, start, end)
	if err != nil {
		requests.InternalError(c, err)
		return
	}
	for rows.Next() {
		var kind string
		var task calendarTask
		if err := rows.Scan(&kind, &task.ID, &task.Name, &task.At, &task.Completed, &task.Recurring, &task.OccurrenceDone); err != nil {
			rows.Close()
			requests.InternalError(c, err)
			return
		}
		if index, ok := positions[task.At.In(location).Format("2006-01-02")]; ok {
			if kind == "created" {
				days[index].CreatedTasks = append(days[index].CreatedTasks, task)
			} else {
				days[index].ClosedTasks = append(days[index].ClosedTasks, task)
			}
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		requests.InternalError(c, err)
		return
	}
	rows, err = db.QueryContext(c.Request.Context(), `SELECT r.settings,t.id,t.name,t.completed,t.recurring,t.occurrence_done FROM reminders r JOIN todos t ON t.id=r.todo_id WHERE t.user_id=$1 AND NOT t.completed ORDER BY t.name,r.id`, userID)
	if err != nil {
		requests.InternalError(c, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		var schedule reminder.Reminder
		var task calendarTask
		if err := rows.Scan(&raw, &task.ID, &task.Name, &task.Completed, &task.Recurring, &task.OccurrenceDone); err != nil {
			requests.InternalError(c, err)
			return
		}
		if err := json.Unmarshal(raw, &schedule); err != nil {
			requests.InternalError(c, err)
			return
		}
		after := start.Add(-time.Nanosecond)
		for {
			next, err := reminder.NextFire(schedule, after)
			if err != nil {
				requests.InternalError(c, err)
				return
			}
			if next == nil || !next.Before(end) {
				break
			}
			if index, ok := positions[next.In(location).Format("2006-01-02")]; ok {
				task.At = *next
				days[index].ScheduledTasks = append(days[index].ScheduledTasks, task)
			}
			after = *next
		}
	}
	if err := rows.Err(); err != nil {
		requests.InternalError(c, err)
		return
	}
	for i := range days {
		days[i].Created = len(days[i].CreatedTasks)
		days[i].Completed = len(days[i].ClosedTasks)
		days[i].Reminders = len(days[i].ScheduledTasks)
		days[i].Net = days[i].Created - days[i].Completed
	}
	c.Header("Cache-Control", "private, no-store")
	c.JSON(200, requests.ResponseWrapper(gin.H{"month": month.Format("2006-01"), "days": days}))
}
