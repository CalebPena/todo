DROP TRIGGER todo_completion_time ON todos;
DROP FUNCTION set_todo_completion_time();
ALTER TABLE todos DROP COLUMN completed_at;
