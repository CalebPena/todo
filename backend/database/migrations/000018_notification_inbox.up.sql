ALTER TABLE push_events ADD COLUMN received_at TIMESTAMPTZ;
UPDATE push_events SET received_at=due_at WHERE due_at<=NOW();
CREATE INDEX push_events_inbox ON push_events(user_id,received_at,due_at) WHERE NOT action_used;
UPDATE push_events e SET action_used=TRUE FROM todos t
WHERE t.id=e.todo_id AND (t.completed OR (t.recurring AND t.occurrence_done));
