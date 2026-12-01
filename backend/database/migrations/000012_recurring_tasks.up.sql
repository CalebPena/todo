ALTER TABLE todos ADD COLUMN recurring BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE todos ADD COLUMN occurrence_done BOOLEAN NOT NULL DEFAULT FALSE;

UPDATE todos t SET recurring=TRUE, occurrence_done=t.completed, completed=FALSE
WHERE EXISTS (SELECT 1 FROM reminders r WHERE r.todo_id=t.id AND r.settings->>'repeat'<>'none');

CREATE FUNCTION sync_task_recurrence() RETURNS TRIGGER AS $$
DECLARE
    task_id INT;
    active BOOLEAN;
BEGIN
    IF TG_OP='DELETE' THEN task_id := OLD.todo_id; ELSE task_id := NEW.todo_id; END IF;
    PERFORM id FROM todos WHERE id=task_id FOR UPDATE;
    SELECT EXISTS(SELECT 1 FROM reminders WHERE todo_id=task_id AND settings->>'repeat'<>'none') INTO active;
    UPDATE todos SET recurring=active,
        occurrence_done=CASE WHEN active THEN occurrence_done OR completed ELSE FALSE END,
        completed=CASE WHEN active THEN FALSE ELSE completed END
        WHERE id=task_id;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER reminders_sync_recurrence AFTER INSERT OR UPDATE OF settings OR DELETE ON reminders
FOR EACH ROW EXECUTE FUNCTION sync_task_recurrence();
