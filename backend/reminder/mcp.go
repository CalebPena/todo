package reminder

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"
	"todo/auth"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func NewID() (string, error) {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", err
	}
	bytes[6] = bytes[6]&0x0f | 0x40
	bytes[8] = bytes[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", bytes[:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:]), nil
}

type collectionInput struct {
	TaskID *int `json:"task_id,omitempty" jsonschema:"Required for reminders: the owning task ID. Omit for quicksets."`
}

type saveInput[T any] struct {
	collectionInput
	Item T `json:"item" jsonschema:"Complete reminder or quickset settings. Updates replace all settings. Omit item.id only when creating."`
}

type deleteInput struct {
	collectionInput
	ID string `json:"id" jsonschema:"Reminder or quickset UUID from the list tool."`
}

type listOutput[T any] struct {
	Items []T `json:"items"`
}
type itemOutput[T any] struct {
	Item T `json:"item"`
}
type deleteOutput struct {
	Deleted bool `json:"deleted"`
}

type applyQuicksetInput struct {
	TaskID     int    `json:"task_id"`
	QuicksetID string `json:"quickset_id" jsonschema:"Saved quickset UUID from list_reminder_quicksets."`
	Timezone   string `json:"timezone" jsonschema:"The user's IANA timezone. Offsets are calculated from the current date and time in this timezone."`
}

func mcpError(err error) error {
	if err == nil {
		return nil
	}
	var invalid ValidationError
	if errors.As(err, &invalid) || errors.Is(err, ErrConflict) {
		return err
	}
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("Task, reminder, or quickset not found")
	}
	log.Printf("MCP reminder operation: %v", err)
	return errors.New("Unable to read or update reminders or quicksets")
}

func RegisterMCP(server *mcp.Server, db *sql.DB, user auth.User) {
	registerCollection[Reminder](server, db, user, true, "reminder", "reminders", func(r *Reminder) *string { return &r.ID })
	registerCollection[Quickset](server, db, user, false, "reminder_quickset", "reminder_quicksets", func(q *Quickset) *string { return &q.ID })
	mcp.AddTool(server, &mcp.Tool{Name: "apply_reminder_quickset", Description: "Create a task reminder using one of your saved quicksets, resolved from now in your timezone. Calendar offsets carry into larger units. Returns the saved explicit schedule. Push delivery requires notifications enabled on a device."}, func(ctx context.Context, _ *mcp.CallToolRequest, input applyQuicksetInput) (*mcp.CallToolResult, itemOutput[Reminder], error) {
		quicksets, err := Open(ctx, db, user, nil)
		if err != nil {
			return nil, itemOutput[Reminder]{}, mcpError(err)
		}
		raw, err := quicksets.Get(ctx, input.QuicksetID)
		if err != nil {
			return nil, itemOutput[Reminder]{}, mcpError(err)
		}
		var quickset Quickset
		if err := json.Unmarshal(raw, &quickset); err != nil {
			return nil, itemOutput[Reminder]{}, mcpError(err)
		}
		item, err := ApplyQuickset(quickset, time.Now(), input.Timezone)
		if err != nil {
			return nil, itemOutput[Reminder]{}, mcpError(err)
		}
		store, err := Open(ctx, db, user, &input.TaskID)
		if err != nil {
			return nil, itemOutput[Reminder]{}, mcpError(err)
		}
		data, err := json.Marshal(item)
		if err == nil {
			err = store.Save(ctx, data, item.ID, true)
		}
		if err != nil {
			return nil, itemOutput[Reminder]{}, mcpError(err)
		}
		return nil, itemOutput[Reminder]{Item: item}, nil
	})
}

func registerCollection[T any](server *mcp.Server, db *sql.DB, user auth.User, task bool, singular, plural string, itemID func(*T) *string) {
	open := func(ctx context.Context, input collectionInput) (*Store, error) {
		if task && input.TaskID == nil {
			return nil, ValidationError("task_id is required for reminders")
		}
		if !task && input.TaskID != nil {
			return nil, ValidationError("Quicksets belong to your account; omit task_id")
		}
		return Open(ctx, db, user, input.TaskID)
	}
	scope := "account-wide reminder quicksets"
	if task {
		scope = "reminders for a task (task_id required)"
	}
	mcp.AddTool(server, &mcp.Tool{Name: "list_" + plural, Description: "List your saved " + scope + ". Returns complete settings and IDs. Push delivery requires notifications enabled on a device.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, func(ctx context.Context, _ *mcp.CallToolRequest, input collectionInput) (*mcp.CallToolResult, listOutput[T], error) {
		store, err := open(ctx, input)
		if err != nil {
			return nil, listOutput[T]{}, mcpError(err)
		}
		raw, err := store.List(ctx)
		if err != nil {
			return nil, listOutput[T]{}, mcpError(err)
		}
		items := make([]T, 0, len(raw))
		for _, data := range raw {
			var item T
			if err := json.Unmarshal(data, &item); err != nil {
				return nil, listOutput[T]{}, mcpError(err)
			}
			items = append(items, item)
		}
		return nil, listOutput[T]{Items: items}, nil
	})
	for _, create := range []bool{true, false} {
		verb := "update_"
		description := "Replace a saved " + singular + " using its item.id and complete settings. "
		if create {
			verb = "create_"
			description = "Create a saved " + singular + ". Omit item.id to generate a UUID. "
		}
		if task {
			description += "Supply task_id and an explicit local date, time, timezone, and repeat settings. Saves and schedules push delivery to devices with notifications enabled."
		} else {
			description += "Quicksets configure each year/month/day/hour/minute as keep, offset, or set, plus repeat settings. Offsets start from now and carry across unit boundaries. Apply year, month, day, hour, minute in order; month/year offsets clamp to a valid day. Saving a quickset does not create a task reminder. Use apply_reminder_quickset to create a reminder from one."
		}
		mcp.AddTool(server, &mcp.Tool{Name: verb + singular, Description: description}, func(ctx context.Context, _ *mcp.CallToolRequest, input saveInput[T]) (*mcp.CallToolResult, itemOutput[T], error) {
			store, err := open(ctx, input.collectionInput)
			if err != nil {
				return nil, itemOutput[T]{}, mcpError(err)
			}
			id := itemID(&input.Item)
			if create && *id == "" {
				*id, err = NewID()
				if err != nil {
					return nil, itemOutput[T]{}, mcpError(err)
				}
			}
			raw, err := json.Marshal(input.Item)
			if err == nil {
				err = store.Save(ctx, raw, *id, create)
			}
			if err != nil {
				return nil, itemOutput[T]{}, mcpError(err)
			}
			return nil, itemOutput[T]{Item: input.Item}, nil
		})
	}
	mcp.AddTool(server, &mcp.Tool{Name: "delete_" + singular, Description: "Permanently remove a saved " + singular + " by UUID. Ask for confirmation first. Removing a quickset does not remove reminders already created from it.", Annotations: &mcp.ToolAnnotations{DestructiveHint: boolPointer(true)}}, func(ctx context.Context, _ *mcp.CallToolRequest, input deleteInput) (*mcp.CallToolResult, deleteOutput, error) {
		store, err := open(ctx, input.collectionInput)
		if err == nil {
			err = store.Delete(ctx, input.ID)
		}
		return nil, deleteOutput{Deleted: err == nil}, mcpError(err)
	})
}

func boolPointer(value bool) *bool { return &value }
