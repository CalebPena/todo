package reminder

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"todo/auth"
	"todo/database"
	"todo/requests"

	"github.com/gin-gonic/gin"
)

type Schedule struct {
	Repeat   string `json:"repeat" jsonschema:"none, daily, weekly, monthly, yearly, or custom"`
	Interval int    `json:"interval" jsonschema:"Repeat interval from 1 to 10000. Use 1 for presets."`
	Unit     string `json:"unit" jsonschema:"days, weeks, months, or years. Used for custom repeats."`
	Weekdays []int  `json:"weekdays" jsonschema:"Selected weekdays: Sunday=0 through Saturday=6. Required for weekly repeats; otherwise use an empty array."`
}

func (s Schedule) validate() error {
	if s.Weekdays == nil {
		return fmt.Errorf("Weekdays must be an array")
	}
	if !oneOf(s.Repeat, "none", "daily", "weekly", "monthly", "yearly", "custom") || !oneOf(s.Unit, "days", "weeks", "months", "years") || s.Interval < 1 || s.Interval > 10000 {
		return fmt.Errorf("Choose a valid repeat schedule")
	}
	seen := map[int]bool{}
	for _, day := range s.Weekdays {
		if day < 0 || day > 6 || seen[day] {
			return fmt.Errorf("Choose valid weekdays")
		}
		seen[day] = true
	}
	if (s.Repeat == "weekly" || s.Repeat == "custom" && s.Unit == "weeks") && len(seen) == 0 {
		return fmt.Errorf("Choose at least one weekday")
	}
	return nil
}

func oneOf(value string, options ...string) bool {
	for _, option := range options {
		if value == option {
			return true
		}
	}
	return false
}

type Adjustment struct {
	Mode  string `json:"mode" jsonschema:"keep, offset, or set"`
	Value int    `json:"value" jsonschema:"Integer offset or absolute value. For keep use 0. Month=1-12; day=1-31; hour=0-23; minute=0-59."`
}

type Quickset struct {
	ID     string     `json:"id,omitempty" jsonschema:"UUID. Omit when creating; required when updating."`
	Name   string     `json:"name"`
	Year   Adjustment `json:"year"`
	Month  Adjustment `json:"month"`
	Day    Adjustment `json:"day"`
	Hour   Adjustment `json:"hour"`
	Minute Adjustment `json:"minute"`
	Schedule
}

type Reminder struct {
	ID       string `json:"id,omitempty" jsonschema:"UUID. Omit when creating; required when updating."`
	Date     string `json:"date" jsonschema:"Start date as YYYY-MM-DD. Monthly repeats use this day of month and skip months without it."`
	Time     string `json:"time" jsonschema:"Local time as HH:MM in 24-hour format."`
	Timezone string `json:"timezone" jsonschema:"IANA timezone, for example America/New_York or UTC. Do not guess the user's timezone."`
	Schedule
}

var uuid = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func validateQuickset(raw json.RawMessage) (string, error) {
	var q Quickset
	if err := json.Unmarshal(raw, &q); err != nil {
		return "", fmt.Errorf("Invalid quickset")
	}
	if !uuid.MatchString(q.ID) || strings.TrimSpace(q.Name) == "" || len(q.Name) > 100 {
		return "", fmt.Errorf("Enter a name of up to 100 bytes")
	}
	units := []struct {
		adjustment Adjustment
		min, max   int
	}{{q.Year, 1, 9999}, {q.Month, 1, 12}, {q.Day, 1, 31}, {q.Hour, 0, 23}, {q.Minute, 0, 59}}
	for _, unit := range units {
		a := unit.adjustment
		if !oneOf(a.Mode, "keep", "offset", "set") || a.Value < -10000 || a.Value > 10000 || a.Mode == "set" && (a.Value < unit.min || a.Value > unit.max) {
			return "", fmt.Errorf("Choose valid time-unit settings")
		}
	}
	return q.ID, q.Schedule.validate()
}

func validateReminder(raw json.RawMessage) (string, error) {
	var r Reminder
	if err := json.Unmarshal(raw, &r); err != nil {
		return "", fmt.Errorf("Invalid reminder")
	}
	return r.ID, r.Validate()
}

func (r Reminder) Validate() error {
	if !uuid.MatchString(r.ID) {
		return fmt.Errorf("Invalid reminder ID")
	}
	if _, err := time.Parse("2006-01-02", r.Date); err != nil {
		return fmt.Errorf("Choose a valid date")
	}
	if _, err := time.Parse("15:04", r.Time); err != nil {
		return fmt.Errorf("Choose a valid time")
	}
	if r.Timezone == "" {
		return fmt.Errorf("Choose a timezone")
	}
	if _, err := time.LoadLocation(r.Timezone); err != nil {
		return fmt.Errorf("Choose a valid timezone")
	}
	return r.Schedule.validate()
}

func (r Reminder) Insert(tx *sql.Tx, todoID int) error {
	settings, err := json.Marshal(r)
	if err != nil {
		return err
	}
	next, err := FirstFire(r, time.Now())
	if err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO reminders (id, todo_id, settings, next_fire_at, schedule_initialized) VALUES ($1, $2, $3, $4, TRUE)", r.ID, todoID, string(settings), next)
	return err
}

func QuicksetRoutes(group *gin.RouterGroup) {
	group.PUT("/default", defaultHandler)
	routes(group, false)
}
func TaskRoutes(group *gin.RouterGroup) { routes(group.Group("/:id/reminders"), true) }

func routes(group *gin.RouterGroup, task bool) {
	group.GET("", handler(task))
	group.POST("", handler(task))
	group.PUT("/:reminderId", handler(task))
	group.DELETE("/:reminderId", handler(task))
}

func handler(task bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var taskID *int
		if task {
			id, err := strconv.Atoi(c.Param("id"))
			if err != nil {
				c.JSON(400, requests.ErrorResponseWrapper("Invalid task ID"))
				return
			}
			taskID = &id
		}
		store, err := Open(c.Request.Context(), database.GetDb(c), auth.GetUser(c), taskID)
		if err != nil {
			httpError(c, err)
			return
		}
		if c.Request.Method == http.MethodGet {
			items, err := store.List(c.Request.Context())
			if err != nil {
				httpError(c, err)
				return
			}
			response := gin.H{"items": items}
			if !task {
				id, err := DefaultQuicksetID(c.Request.Context(), database.GetDb(c), auth.GetUser(c))
				if err != nil {
					httpError(c, err)
					return
				}
				response["defaultQuicksetId"] = id
			}
			c.JSON(200, requests.ResponseWrapper(response))
			return
		}
		id := c.Param("reminderId")
		if c.Request.Method == http.MethodDelete {
			if err := store.Delete(c.Request.Context(), id); err != nil {
				httpError(c, err)
				return
			}
			c.JSON(200, requests.ResponseWrapper(gin.H{}))
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16384)
		var raw json.RawMessage
		if err := c.ShouldBindJSON(&raw); err != nil {
			requests.InvalidJson(c)
			return
		}
		if err := store.Save(c.Request.Context(), raw, id, c.Request.Method == http.MethodPost); err != nil {
			httpError(c, err)
			return
		}
		c.JSON(200, requests.ResponseWrapper(gin.H{"item": raw}))
	}
}

func httpError(c *gin.Context, err error) {
	var invalid ValidationError
	switch {
	case errors.As(err, &invalid):
		c.JSON(400, requests.ErrorResponseWrapper(err.Error()))
	case errors.Is(err, sql.ErrNoRows):
		c.JSON(404, requests.ErrorResponseWrapper("Task, reminder, or quickset not found"))
	case errors.Is(err, ErrConflict):
		c.JSON(409, requests.ErrorResponseWrapper(err.Error()))
	default:
		requests.InternalError(c, err)
	}
}
