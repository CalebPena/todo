ALTER TABLE users ADD COLUMN default_quickset_id UUID REFERENCES reminder_quicksets(id) ON DELETE SET NULL;
ALTER TABLE users DROP COLUMN default_reminder;
