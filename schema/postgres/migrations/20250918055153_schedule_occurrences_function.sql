-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION generate_schedule_occurrences()
RETURNS TRIGGER AS $$
DECLARE
    rec RECORD;
    next_occurrence_date TIMESTAMPTZ;
    occurrence_exists BOOLEAN;
BEGIN
    rec := NEW;

    -- Process both periodic and one-time schedules with status 'pending' or 'active'
    IF rec.status IN ('pending', 'active') THEN
        -- Handle one-time schedules
        IF rec.type = 'one-time' THEN
            -- Check if an occurrence already exists
            SELECT EXISTS (
                SELECT 1
                FROM schedule_occurrences
                WHERE schedule_id = rec.id
                AND occurrence_start_date = rec.start_date
            ) INTO occurrence_exists;

            -- Insert single occurrence if it doesn't exist
            IF NOT occurrence_exists THEN
                INSERT INTO schedule_occurrences (
                    id,
                    schedule_id,
                    occurrence_start_date,
                    occurrence_start_time,
                    occurrence_end_date,
                    occurrence_end_time,
                    status,
                    latitude,
                    longitude,
                    address,
                    city,
                    region,
                    state,
                    postcode,
                    country,
                    timezone,
                    gmap_iframe,
                    created_at,
                    updated_at
                )
                VALUES (
                    nanoid('occ_'),
                    rec.id,
                    rec.start_date,
                    rec.start_time,
                    rec.end_date,
                    rec.end_time,
                    'scheduled',
                    rec.latitude,
                    rec.longitude,
                    rec.address,
                    rec.city,
                    rec.region,
                    rec.state,
                    rec.postcode,
                    rec.country,
                    rec.timezone,
                    rec.gmap_iframe,
                    CURRENT_TIMESTAMP,
                    CURRENT_TIMESTAMP
                );
            END IF;

        -- Handle periodic schedules
        ELSIF rec.type = 'periodic' AND (rec.schedule_expiry_date IS NULL OR rec.schedule_expiry_date >= CURRENT_TIMESTAMP) THEN
            next_occurrence_date := rec.start_date;

            -- Adjust for start_day if interval is 'week'
            IF rec.interval = 'week' AND rec.start_day IS NOT NULL THEN
                WHILE EXTRACT(DOW FROM next_occurrence_date) + 1 != rec.start_day LOOP
                    next_occurrence_date := next_occurrence_date + INTERVAL '1 day';
                END LOOP;
            END IF;

            -- Generate occurrences up to 30 days ahead
            WHILE next_occurrence_date <= CURRENT_TIMESTAMP + INTERVAL '30 days'
            AND (rec.schedule_expiry_date IS NULL OR next_occurrence_date <= rec.schedule_expiry_date)
            LOOP
                -- Check if an occurrence already exists
                SELECT EXISTS (
                    SELECT 1
                    FROM schedule_occurrences
                    WHERE schedule_id = rec.id
                    AND occurrence_start_date = next_occurrence_date
                ) INTO occurrence_exists;

                -- Insert new occurrence if it doesn't exist
                IF NOT occurrence_exists THEN
                    INSERT INTO schedule_occurrences (
                        id,
                        schedule_id,
                        occurrence_start_date,
                        occurrence_start_time,
                        occurrence_end_date,
                        occurrence_end_time,
                        status,
                        latitude,
                        longitude,
                        address,
                        city,
                        region,
                        state,
                        postcode,
                        country,
                        timezone,
                        gmap_iframe,
                        created_at,
                        updated_at
                    )
                    VALUES (
                        nanoid('occ_'),
                        rec.id,
                        next_occurrence_date,
                        rec.start_time,
                        CASE
                            WHEN rec.end_date IS NOT NULL AND rec.end_date > rec.start_date
                            THEN next_occurrence_date + (rec.end_date - rec.start_date)
                            ELSE next_occurrence_date
                        END,
                        rec.end_time,
                        'scheduled',
                        rec.latitude,
                        rec.longitude,
                        rec.address,
                        rec.city,
                        rec.region,
                        rec.state,
                        rec.postcode,
                        rec.country,
                        rec.timezone,
                        rec.gmap_iframe,
                        CURRENT_TIMESTAMP,
                        CURRENT_TIMESTAMP
                    );
                END IF;

                -- Increment to the next occurrence
                next_occurrence_date := next_occurrence_date + (
                    rec.interval_unit * (CASE rec.interval
                        WHEN 'second'  THEN INTERVAL '1 second'
                        WHEN 'minute'  THEN INTERVAL '1 minute'
                        WHEN 'hour'    THEN INTERVAL '1 hour'
                        WHEN 'day'     THEN INTERVAL '1 day'
                        WHEN 'week'    THEN INTERVAL '1 week'
                        WHEN 'month'   THEN INTERVAL '1 month'
                        WHEN 'quarter' THEN INTERVAL '3 months'
                        WHEN 'year'    THEN INTERVAL '1 year'
                        WHEN 'decade'  THEN INTERVAL '10 years'
                    END)
                );
            END LOOP;
        END IF;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE TRIGGER trg_schedules_after_insert
AFTER INSERT ON schedules
FOR EACH ROW EXECUTE FUNCTION generate_schedule_occurrences();

CREATE OR REPLACE TRIGGER trg_schedules_after_update
AFTER UPDATE ON schedules
FOR EACH ROW
WHEN (OLD IS DISTINCT FROM NEW)
EXECUTE FUNCTION generate_schedule_occurrences();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER trg_schedules_after_insert ON schedules;
DROP TRIGGER trg_schedules_after_update ON schedules;
DROP FUNCTION generate_schedule_occurrences();
-- +goose StatementEnd
