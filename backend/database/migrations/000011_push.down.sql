DROP TABLE push_events;
DROP TABLE push_subscriptions;
DROP TABLE push_preferences;
DROP TABLE push_config;
DROP INDEX reminders_due;
ALTER TABLE reminders DROP COLUMN next_fire_at;
ALTER TABLE reminders DROP COLUMN schedule_initialized;
