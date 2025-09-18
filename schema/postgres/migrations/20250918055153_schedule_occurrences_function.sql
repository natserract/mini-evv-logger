-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION generate_occurrences()
RETURNS trigger AS $$
DECLARE
    sched_id varchar(50);
    sched RECORD;
    occ_start timestamptz;
    occ_end timestamptz;
    interval_str interval;
BEGIN
    sched_id := NEW.id;  -- use NEW inside trigger

    -- Fetch the schedule
    SELECT * INTO sched FROM schedules WHERE id = sched_id;

    -- Delete existing occurrences for this schedule (for regen on update)
    DELETE FROM schedule_occurrences WHERE schedule_id = sched_id;

    IF sched.type = 'one-time' THEN
        -- Simple: one occurrence
        occ_start := sched.start_date;
        occ_end := CASE
            WHEN sched.start_time IS NOT NULL AND sched.end_time IS NOT NULL THEN occ_start + (sched.end_time - sched.start_time)
            WHEN sched.end_date IS NOT NULL THEN sched.end_date
            ELSE NULL
        END;
        INSERT INTO schedule_occurrences (schedule_id, occurrence_start, occurrence_end, status, user_id, name, type, level /* add other denorm fields */)
        VALUES (sched_id, occ_start, occ_end, 'pending', sched.user_id, sched.name, sched.type, sched.level /* etc. */);
    ELSIF sched.type = 'periodic' THEN
        -- Compute interval
        interval_str := (sched.interval_unit || ' ' || sched.interval)::interval;

        -- Generate series, adjusting for start_day if weekly
        FOR occ_start IN
            SELECT generate_series(sched.start_date, COALESCE(sched.schedule_expiry_date, sched.end_date), interval_str) AS dt
        LOOP
            -- For weekly: Skip if day of week doesn't match start_day (assuming 1=Sunday, adjust as needed)
            IF sched.interval = 'week' AND EXTRACT(DOW FROM occ_start) != sched.start_day THEN
                CONTINUE;
            END IF;

            occ_end := CASE
                WHEN sched.start_time IS NOT NULL AND sched.end_time IS NOT NULL THEN occ_start + (sched.end_time - sched.start_time)
                ELSE NULL  -- All-day or no end
            END;

            -- Apply grace_period? No, handle marking 'missed' separately in a job

            INSERT INTO schedule_occurrences (schedule_id, occurrence_start, occurrence_end, status, user_id, name, type, level /* etc. */)
            VALUES (sched_id, occ_start, occ_end, 'pending', sched.user_id, sched.name, sched.type, sched.level /* etc. */);
        END LOOP;
    END IF;

    RETURN NEW; -- must return NEW in AFTER triggers
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE TRIGGER trg_schedules_after_insert
AFTER INSERT ON schedules
FOR EACH ROW EXECUTE FUNCTION generate_occurrences();

CREATE OR REPLACE TRIGGER trg_schedules_after_update
AFTER UPDATE ON schedules
FOR EACH ROW
WHEN (OLD IS DISTINCT FROM NEW)
EXECUTE FUNCTION generate_occurrences();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER trg_schedules_after_insert ON schedules;
DROP TRIGGER trg_schedules_after_update ON schedules;
DROP FUNCTION generate_occurrences();
-- +goose StatementEnd
