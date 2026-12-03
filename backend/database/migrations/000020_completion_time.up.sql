ALTER TABLE todos ADD COLUMN completed_at TIMESTAMPTZ;

CREATE FUNCTION set_todo_completion_time() RETURNS trigger AS $$
BEGIN
    IF NEW.completed AND NOT OLD.completed THEN
        NEW.completed_at := NOW();
    ELSIF NOT NEW.completed THEN
        NEW.completed_at := NULL;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER todo_completion_time BEFORE UPDATE OF completed ON todos
FOR EACH ROW EXECUTE FUNCTION set_todo_completion_time();

CREATE INDEX todos_completed_at_idx ON todos (user_id, completed_at)
WHERE completed_at IS NOT NULL AND NOT recurring;
