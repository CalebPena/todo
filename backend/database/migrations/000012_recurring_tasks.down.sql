DROP TRIGGER reminders_sync_recurrence ON reminders;
DROP FUNCTION sync_task_recurrence();
ALTER TABLE todos DROP COLUMN occurrence_done;
ALTER TABLE todos DROP COLUMN recurring;
