ALTER TABLE reminders ADD COLUMN next_fire_at TIMESTAMPTZ;
ALTER TABLE reminders ADD COLUMN schedule_initialized BOOLEAN NOT NULL DEFAULT FALSE;
CREATE INDEX reminders_due ON reminders(next_fire_at) WHERE next_fire_at IS NOT NULL;

CREATE TABLE push_config (
    id BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (id),
    public_key TEXT NOT NULL,
    private_key TEXT NOT NULL
);
CREATE TABLE push_preferences (
    user_id INT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    snooze_minutes INT NOT NULL DEFAULT 10 CHECK (snooze_minutes BETWEEN 1 AND 10080)
);
CREATE TABLE push_subscriptions (
    id BIGSERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    endpoint TEXT UNIQUE NOT NULL,
    p256dh TEXT NOT NULL,
    auth TEXT NOT NULL
);
CREATE INDEX push_subscriptions_user ON push_subscriptions(user_id);
CREATE TABLE push_events (
    id UUID PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    todo_id INT NOT NULL REFERENCES todos(id) ON DELETE CASCADE,
    reminder_id UUID NOT NULL REFERENCES reminders(id) ON DELETE CASCADE,
    due_at TIMESTAMPTZ NOT NULL,
    action_token TEXT UNIQUE NOT NULL,
    action_used BOOLEAN NOT NULL DEFAULT FALSE,
    finished_at TIMESTAMPTZ,
    lease_until TIMESTAMPTZ,
    retry_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    attempts INT NOT NULL DEFAULT 0,
    delivered BIGINT[] NOT NULL DEFAULT '{}'
);
CREATE INDEX push_events_due ON push_events(due_at, retry_at) WHERE finished_at IS NULL;
