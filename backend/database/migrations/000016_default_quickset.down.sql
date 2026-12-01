DROP TRIGGER users_create_default_quickset ON users;
DROP FUNCTION create_default_quickset();
ALTER TABLE users ADD COLUMN default_reminder JSONB;
UPDATE users u SET default_reminder=q.settings-'id'-'name' FROM reminder_quicksets q WHERE q.id=u.default_quickset_id;
DELETE FROM reminder_quicksets WHERE id IN(SELECT default_quickset_id FROM users);
ALTER TABLE users DROP COLUMN default_quickset_id;
