-- +goose Up
-- +goose StatementBegin

-- users
CREATE TABLE users (
    id varchar(50) DEFAULT nanoid('user_'),
    is_superuser bool DEFAULT false NOT NULL,
    "name" varchar(150) NOT NULL,
    username varchar(150) NOT NULL,
    email varchar(255) NOT NULL,
    password_hash varchar(255) NOT NULL,
    email_verified bool DEFAULT false NULL,
    avatar_url varchar(255) NULL,
    phone_number varchar(512) NULL,
    whatsapp_number varchar(512) NULL,
    created_at timestamptz DEFAULT CURRENT_TIMESTAMP NULL,
    updated_at timestamptz DEFAULT CURRENT_TIMESTAMP NULL,
    deleted_at timestamp NULL,
    CONSTRAINT users_pkey PRIMARY KEY (id),
    CONSTRAINT users_username_email_key UNIQUE (username, email)
);

CREATE INDEX idx_users_id ON users(id);
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_email ON users(email);

-- schedules
DROP TYPE IF EXISTS schedule_level_enum;
CREATE TYPE schedule_level_enum AS ENUM (
	'high',
	'medium',
	'low');

DROP TYPE IF EXISTS schedule_type_enum;
CREATE TYPE schedule_type_enum AS ENUM (
		'periodic',
		'one-time');

DROP TYPE IF EXISTS schedule_interval_enum;
CREATE TYPE schedule_interval_enum AS ENUM (
			'second',
			'minute',
			'hour',
			'day',
			'week',
			'month',
			'quarter',
			'year',
			'decade',
			'unset');

DROP TYPE IF EXISTS schedule_status_enum;
CREATE TYPE schedule_status_enum AS ENUM (
			'scheduled',
			'in_progress',
			'completed',
			'cancelled');

CREATE TABLE schedules (
    id varchar(50) DEFAULT nanoid('sch_'),
    user_id varchar(50) NOT NULL REFERENCES users(id),
    "name" varchar(100) NOT NULL,
    "type" schedule_type_enum NOT NULL,
    status schedule_status_enum NOT NULL,
    start_date timestamptz NOT NULL,
    start_time timestamptz NULL,
    end_date timestamptz NULL,
    end_time timestamptz NULL,
    schedule_expiry_date TIMESTAMPTZ, -- For periodic schedules, defines when the schedule stops creating new occurrences
    -- For example, if the interval is per week, but the start day is a specific day, such as Tuesday.
    -- Then, every Tuesday within a one-week period, Tuesday and the following Tuesday, this schedule will run.
    -- Note: This schedule is suitable for `periodic` schedule types.
    start_day SMALLINT CHECK (start_day BETWEEN 1 AND 7) NULL,
    "interval" schedule_interval_enum DEFAULT 'day' NULL,
    interval_unit INT CHECK (interval_unit > 0), -- Multiplier for interval (e.g., 2 for every 2 weeks)
    grace_period INT CHECK (grace_period >= 0) DEFAULT 0, -- Grace period in minutes for delayed execution
    max_missed_occurrences INT CHECK (max_missed_occurrences >= 0) DEFAULT 5, -- Max missed occurrences before pausing/cancelling

    -- Geo location
    latitude double precision,
    longitude double precision,
    address text NULL,
    city VARCHAR(100),
    region VARCHAR(100),
    state VARCHAR(100),
    postcode VARCHAR(20),
    country VARCHAR(100),
    timezone VARCHAR(50),
    gmap_iframe TEXT NOT NULL,

    "level" schedule_level_enum NOT NULL,
    description text NULL,
    video_url text NULL,
    thumbnail_url text NULL,
    notes text NULL,
    created_at timestamp DEFAULT CURRENT_TIMESTAMP NULL,
    updated_at timestamp DEFAULT CURRENT_TIMESTAMP NULL,
    deleted_at timestamp NULL,
    CONSTRAINT schedules_pkey PRIMARY KEY (id),
    CONSTRAINT valid_date_range CHECK (
        (type = 'one-time' AND end_date IS NOT NULL AND end_date >= start_date) OR
        (type = 'periodic' AND (end_date IS NULL OR end_date >= start_date))
    ),
    CONSTRAINT valid_time_range CHECK (
        (end_time IS NULL OR start_time IS NULL) OR (end_time >= start_time)
    ),
    CONSTRAINT valid_periodic_fields CHECK (
        (type = 'periodic' AND interval_unit IS NOT NULL) OR
        (type = 'one-time' AND interval_unit IS NULL)
    ),
    CONSTRAINT valid_start_day CHECK (
        (interval = 'week' AND start_day IS NOT NULL) OR
        (interval != 'week' AND start_day IS NULL)
    )
);

CREATE INDEX idx_schedules_user_id ON schedules(user_id);
CREATE INDEX idx_schedules_status ON schedules(status);
CREATE INDEX idx_schedules_type ON schedules("type");

-- Full-text search index for name and description
CREATE INDEX idx_schedules_name_gin ON schedules USING gin(to_tsvector('english', "name"));
CREATE INDEX idx_schedules_description_gin ON schedules USING gin(to_tsvector('english', description))
WHERE description IS NOT NULL;

-- schedule_occurrences
-- to track individual executions of periodic schedules
DROP TYPE IF EXISTS occurrence_status_enum;
CREATE TYPE occurrence_status_enum AS ENUM ('pending', 'in_progress', 'completed', 'missed', 'cancelled');

CREATE TABLE schedule_occurrences (
    id varchar(50) DEFAULT nanoid('occ_'),
    schedule_id varchar(50) NOT NULL REFERENCES schedules(id) ON DELETE CASCADE,
    occurrence_start timestamptz NOT NULL,
    occurrence_end timestamptz NULL,  -- Computed as occurrence_start + (end_time - start_time) if times are set
    status occurrence_status_enum NOT NULL DEFAULT 'pending',
    -- Copy relevant fields from schedules for denormalization (optional, for faster queries)
    user_id varchar(50)NOT NULL REFERENCES users(id),
    name varchar(100) NOT NULL,
    type schedule_type_enum NOT NULL,
    level schedule_level_enum NOT NULL,
    latitude double precision,
    longitude double precision,
    created_at timestamptz DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamptz DEFAULT CURRENT_TIMESTAMP,
    deleted_at timestamptz NULL,
    CONSTRAINT schedule_occurrences_pkey PRIMARY KEY (id)
);
CREATE INDEX idx_occurrences_user_id ON schedule_occurrences(user_id);
CREATE INDEX idx_occurrences_schedule_id ON schedule_occurrences(schedule_id);
CREATE INDEX idx_occurrences_status ON schedule_occurrences(status);
CREATE INDEX idx_occurrences_occurrence_start ON schedule_occurrences(occurrence_start);
CREATE INDEX idx_occurrences_occurrence_date_status ON schedule_occurrences((occurrence_start::timestamptz), status);  -- For today-based queries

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

-- tasks
DROP TYPE IF EXISTS task_status_enum;
CREATE TYPE task_status_enum AS ENUM (
		'not_started',
		'in_progress',
		'completed',
		'cancelled');

CREATE TABLE tasks(
    id varchar(50) DEFAULT nanoid('task_'),
    schedule_id varchar(50) NOT NULL,
    "name" varchar(100) NOT NULL,
    description text NOT NULL,
    status task_status_enum NOT NULL DEFAULT 'not_started',
    completed_at timestamptz NULL,
    cancelled_at timestamptz NULL,
    notes text NULL, -- required if status is 'cancelled', it can either from system or user
    created_at timestamptz DEFAULT CURRENT_TIMESTAMP NULL,
    updated_at timestamptz DEFAULT CURRENT_TIMESTAMP NULL,
    deleted_at timestamp NULL,
    CONSTRAINT tasks_pkey PRIMARY KEY (id),
    CONSTRAINT tasks_schedule_id_fkey FOREIGN KEY (schedule_id) REFERENCES schedules(id)
);

CREATE INDEX idx_tasks_schedule_id ON tasks(schedule_id);
CREATE INDEX idx_tasks_status ON tasks(status);

-- Status transition tracking
CREATE INDEX idx_tasks_status_transitions ON tasks(status, updated_at);
CREATE INDEX idx_tasks_completion_date_range ON tasks(completed_at, status)
WHERE completed_at IS NOT NULL;

-- Full-text search indexes (PostgreSQL)
CREATE INDEX idx_tasks_name_gin ON tasks USING gin(to_tsvector('english', "name"));
CREATE INDEX idx_tasks_description_gin ON tasks USING gin(to_tsvector('english', description));
CREATE INDEX idx_tasks_notes_gin ON tasks USING gin(to_tsvector('english', notes))
WHERE notes IS NOT NULL;

CREATE INDEX idx_tasks_created_at ON tasks(created_at);
CREATE INDEX idx_tasks_updated_at ON tasks(updated_at);
CREATE INDEX idx_tasks_deleted_at ON tasks(deleted_at)
WHERE deleted_at IS NOT NULL;

-- schedule_events
CREATE TABLE schedule_events (
    id varchar(50) DEFAULT nanoid('sch_event_'),
    schedule_id VARCHAR(50) NOT NULL REFERENCES schedules(id) ON DELETE CASCADE,
    task_id VARCHAR(50) NULL REFERENCES tasks(id) ON DELETE CASCADE,
    user_id VARCHAR(50) NULL REFERENCES users(id), -- who triggered the change
    event_type VARCHAR(50) NOT NULL, -- e.g. 'task_created', 'task_updated', 'task_completed', 'task_cancelled'
    old_status task_status_enum NULL,
    new_status task_status_enum NULL,
    notes TEXT NULL,
    metadata JSONB NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP NOT NULL
);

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
DROP TABLE schedule_events;
DROP TABLE schedule_occurrences;
DROP TABLE tasks;
DROP TABLE schedules;
DROP TABLE users;

-- +goose StatementEnd
