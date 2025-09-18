-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION mark_missed_occurrences()
RETURNS INTEGER AS $$
DECLARE
    updated_count INTEGER := 0;
BEGIN
    -- Step 1: Update occurrences that are 'scheduled' and past due (including grace period)
    WITH updated_occurrences AS (
        UPDATE schedule_occurrences so
        SET
            status = 'missed',
            updated_at = CURRENT_TIMESTAMP
        FROM
            schedules s
        WHERE
            so.schedule_id = s.id
            AND so.status = 'scheduled'
            AND so.deleted_at IS NULL
            AND s.deleted_at IS NULL
            AND ((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone + (s.grace_period * INTERVAL '1 minute') < CURRENT_TIMESTAMP
        RETURNING so.schedule_id, s.type
    )
    SELECT COUNT(*) INTO updated_count
    FROM updated_occurrences;

    -- Step 2: Update schedules.status for one-time schedules where occurrence is missed
    UPDATE schedules s
    SET
        status = 'cancelled',
        notes = 'Missed schedule',
        updated_at = CURRENT_TIMESTAMP
    FROM
        schedule_occurrences so
    WHERE
        s.id = so.schedule_id
        AND s.type = 'one-time'
        AND so.status = 'missed'
        AND so.deleted_at IS NULL
        AND s.deleted_at IS NULL;

    -- Step 3: Update schedules.status for periodic schedules
    UPDATE schedules s
    SET
        status = 'cancelled',
        notes = 'Missed schedule',
        updated_at = CURRENT_TIMESTAMP
    WHERE
        s.type = 'periodic'
        AND s.deleted_at IS NULL
        -- Update schedules.status to 'cancelled' when all occurrences of a periodic schedule are marked as 'missed'
        AND EXISTS (
            SELECT 1
            FROM public.schedule_occurrences so
            WHERE
                so.schedule_id = s.id
                AND so.deleted_at IS NULL
            GROUP BY so.schedule_id
            HAVING COUNT(*) = COUNT(NULLIF(so.status, 'missed'))
        );

        -- Update schedules.status for periodic schedules exceeding max_missed_occurrences
        -- AND EXISTS (
        --     SELECT 1
        --     FROM schedule_occurrences so
        --     WHERE
        --         so.schedule_id = s.id
        --         AND so.status = 'missed'
        --         AND so.deleted_at IS NULL
        --     GROUP BY so.schedule_id
        --     HAVING COUNT(*) > s.max_missed_occurrences
        -- );

    RETURN updated_count;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP FUNCTION IF EXISTS mark_missed_occurrences();
-- +goose StatementEnd
