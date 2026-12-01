ALTER TABLE push_events ADD COLUMN undo_state JSONB;
ALTER TABLE push_events ADD COLUMN undo_token UUID;
ALTER TABLE push_events ADD COLUMN undo_expires_at TIMESTAMPTZ;
