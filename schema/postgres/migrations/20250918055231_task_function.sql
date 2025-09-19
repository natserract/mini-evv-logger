-- +goose Up
-- +goose StatementBegin
-- Wrapper function to update tasks with automatic user context
CREATE OR REPLACE FUNCTION update_task_with_user(
    p_task_id varchar(50),
    p_user_id varchar(50),
    p_status task_status_enum DEFAULT NULL,
    p_notes text DEFAULT NULL,
    p_completed_at timestamptz DEFAULT NULL,
    p_cancelled_at timestamptz DEFAULT NULL
)
RETURNS TABLE(id varchar(50), updated_at timestamptz) AS $$
BEGIN
    -- Set user context for this transaction
    PERFORM set_user_context(p_user_id);

    -- Lock the row to prevent concurrent updates
    PERFORM 1 FROM tasks WHERE tasks.id = p_task_id FOR UPDATE;

    -- If not found, exit early
    IF NOT FOUND THEN
        RAISE EXCEPTION 'Task with id % not found', p_task_id;
    END IF;

    -- Update the task (trigger will automatically log with user_id)
    RETURN QUERY
    UPDATE tasks
    SET
        status = COALESCE(p_status, status),
        notes = COALESCE(p_notes, notes),
        completed_at = COALESCE(p_completed_at, completed_at),
        cancelled_at = COALESCE(p_cancelled_at, cancelled_at),
        updated_at = clock_timestamp()
    WHERE tasks.id = p_task_id
    RETURNING tasks.id, tasks.updated_at;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION log_task_update()
RETURNS TRIGGER AS $$
DECLARE
    current_user_id varchar(50);
BEGIN
    -- Only log if status or notes have actually changed
    IF OLD.status IS DISTINCT FROM NEW.status OR OLD.notes IS DISTINCT FROM NEW.notes THEN

        -- Try to get current user from session variable
        BEGIN
            current_user_id := current_setting('app.current_user_id', true);
            IF current_user_id = '' THEN
                current_user_id := NULL;
            END IF;
        EXCEPTION
            WHEN OTHERS THEN
                current_user_id := NULL;
        END;

        INSERT INTO schedule_events (
            schedule_id,
            task_id,
            user_id,
            event_type,
            old_status,
            new_status,
            notes,
            metadata
        ) VALUES (
            NEW.schedule_id,
            NEW.id,
            current_user_id,
            CASE
                WHEN OLD.status IS DISTINCT FROM NEW.status AND OLD.notes IS DISTINCT FROM NEW.notes THEN 'task_updated'
                WHEN OLD.status IS DISTINCT FROM NEW.status THEN 'task_status_updated'
                ELSE 'task_notes_updated'
            END,
            OLD.status,
            NEW.status,
            -- Create descriptive notes
            CASE
                WHEN OLD.status IS DISTINCT FROM NEW.status AND OLD.notes IS DISTINCT FROM NEW.notes THEN
                    format('Status: %s → %s. Notes updated.',
                           COALESCE(OLD.status::text, 'null'),
                           COALESCE(NEW.status::text, 'null'))
                WHEN OLD.status IS DISTINCT FROM NEW.status THEN
                    format('Status: %s → %s',
                           COALESCE(OLD.status::text, 'null'),
                           COALESCE(NEW.status::text, 'null'))
                WHEN OLD.notes IS DISTINCT FROM NEW.notes THEN
                    'Task notes updated'
                ELSE 'Task updated'
            END,
            -- Comprehensive metadata
            jsonb_build_object(
                'changes', jsonb_build_object(
                    'status', CASE WHEN OLD.status IS DISTINCT FROM NEW.status
                             THEN jsonb_build_object('from', OLD.status, 'to', NEW.status)
                             ELSE NULL END,
                    'notes', CASE WHEN OLD.notes IS DISTINCT FROM NEW.notes
                            THEN jsonb_build_object('from', OLD.notes, 'to', NEW.notes)
                            ELSE NULL END
                ),
                'timestamps', jsonb_build_object(
                    'updated_at', NEW.updated_at,
                    'completed_at', NEW.completed_at,
                    'cancelled_at', NEW.cancelled_at
                ),
                'trigger_info', jsonb_build_object(
                    'function', 'log_task_update',
                    'triggered_at', CURRENT_TIMESTAMP
                )
            )
        );
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create the trigger
CREATE TRIGGER trigger_log_task_update
    AFTER UPDATE ON tasks
    FOR EACH ROW
    EXECUTE FUNCTION log_task_update();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP FUNCTION update_task_with_user(varchar(50), varchar(50), task_status_enum, text, timestamptz, timestamptz);

DROP TRIGGER trigger_log_task_update ON tasks;
DROP FUNCTION log_task_update();
-- +goose StatementEnd
