ALTER TABLE users ADD COLUMN default_reminder JSONB;
UPDATE users u SET default_reminder=q.settings-'id'-'name'
FROM reminder_quicksets q WHERE q.id=u.default_quickset_id AND q.user_id=u.id;
ALTER TABLE users DROP COLUMN default_quickset_id;
