-- +goose Up
-- +goose StatementBegin
-- Function to set user context for the current transaction
CREATE OR REPLACE FUNCTION set_user_context(p_user_id varchar(50))
RETURNS void AS $$
BEGIN
    PERFORM set_config('app.current_user_id', p_user_id, true);
END;
$$ LANGUAGE plpgsql;

-- Function to get current user context
CREATE OR REPLACE FUNCTION get_user_context()
RETURNS varchar(50) AS $$
BEGIN
    RETURN current_setting('app.current_user_id', true);
EXCEPTION
    WHEN OTHERS THEN
        RETURN NULL;
END;
$$ LANGUAGE plpgsql;

-- Function to clear user context
CREATE OR REPLACE FUNCTION clear_user_context()
RETURNS void AS $$
BEGIN
    PERFORM set_config('app.current_user_id', '', true);
END;
$$ LANGUAGE plpgsql;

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

    -- Update the task (trigger will automatically log with user_id)
    UPDATE tasks
    SET
        status = COALESCE(p_status, status),
        notes = COALESCE(p_notes, notes),
        completed_at = COALESCE(p_completed_at, completed_at),
        cancelled_at = COALESCE(p_cancelled_at, cancelled_at),
        updated_at = clock_timestamp()
    WHERE id = p_task_id;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP FUNCTION update_task_with_user(varchar(50), varchar(50), public.task_status_enum, text, timestamptz, timestamptz);
DROP FUNCTION set_user_context(varchar(50));
DROP FUNCTION get_user_context();
DROP FUNCTION clear_user_context();
-- +goose StatementEnd
