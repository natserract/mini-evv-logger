-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION log_check_in_out(
    p_occurrence_id VARCHAR(50),
    p_check_type check_type_enum,
    p_check_time TIMESTAMPTZ,
    p_latitude DOUBLE PRECISION,
    p_longitude DOUBLE PRECISION,
    p_address TEXT,
    p_city VARCHAR(100),
    p_region VARCHAR(100),
    p_state VARCHAR(100),
    p_postcode VARCHAR(20),
    p_country VARCHAR(100),
    p_timezone VARCHAR(50)
)
RETURNS VOID AS $$
DECLARE
    v_schedule_id VARCHAR(50);
    v_occurrence_status occurrence_status_enum;
BEGIN
    -- Get the schedule_id and current status from schedule_occurrences (no lock)
    SELECT schedule_id, status
    INTO v_schedule_id, v_occurrence_status
    FROM schedule_occurrences
    WHERE id = p_occurrence_id;

    -- Validate that the occurrence exists and is in a valid state
    IF NOT FOUND THEN
        RAISE EXCEPTION 'Occurrence % not found', p_occurrence_id;
    END IF;

    IF v_occurrence_status IN ('cancelled', 'completed') THEN
        RAISE EXCEPTION 'Cannot log % for occurrence % in % status', p_check_type, p_occurrence_id, v_occurrence_status;
    END IF;

    -- Insert into schedule_occurrences_events
    INSERT INTO schedule_occurrences_events (
        id,
        occurrence_id,
        schedule_id,
        check_type,
        check_time,
        latitude,
        longitude,
        address,
        city,
        region,
        state,
        postcode,
        country,
        timezone,
        created_at
    )
    VALUES (
        nanoid('chk_'),
        p_occurrence_id,
        v_schedule_id,
        p_check_type,
        p_check_time,
        p_latitude,
        p_longitude,
        p_address,
        p_city,
        p_region,
        p_state,
        p_postcode,
        p_country,
        p_timezone,
        CURRENT_TIMESTAMP
    );

    -- Update schedule_occurrences based on check_type
    IF p_check_type = 'check_in' THEN
        UPDATE schedule_occurrences
        SET
            check_in_time = p_check_time,
            check_in_latitude = p_latitude,
            check_in_longitude = p_longitude,
            status = 'in_progress',
            updated_at = CURRENT_TIMESTAMP
        WHERE id = p_occurrence_id;
    ELSIF p_check_type = 'check_out' THEN
        UPDATE schedule_occurrences
        SET
            check_out_time = p_check_time,
            check_out_latitude = p_latitude,
            check_out_longitude = p_longitude,
            status = 'completed',
            updated_at = CURRENT_TIMESTAMP
        WHERE id = p_occurrence_id
        AND check_in_time IS NOT NULL; -- Ensure check-in exists
    ELSIF p_check_type = 'cancel' THEN
        UPDATE schedule_occurrences
        SET
            status = 'scheduled',
            updated_at = CURRENT_TIMESTAMP
        WHERE id = p_occurrence_id;
    END IF;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP FUNCTION log_check_in_out;
-- +goose StatementEnd
