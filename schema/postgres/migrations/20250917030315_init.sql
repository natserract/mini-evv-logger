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
            'pending',
			'active',
			'paused',
			'completed',
			'cancelled');

CREATE TABLE schedules (
    id varchar(50) DEFAULT nanoid('sch_'),
    user_id varchar(50) NOT NULL REFERENCES users(id),
    "name" varchar(100) NOT NULL,
    "type" schedule_type_enum NOT NULL,
    status schedule_status_enum NOT NULL,
    start_date timestamptz NOT NULL,
    start_time timetz NULL,
    end_date timestamptz NULL, -- required for periodic
    end_time timetz NULL,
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
        (interval = 'week'::schedule_interval_enum AND start_day IS NOT NULL) OR
        (interval != 'week'::schedule_interval_enum AND start_day IS NULL)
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
CREATE TYPE occurrence_status_enum AS ENUM ('scheduled', 'in_progress', 'completed', 'missed', 'cancelled');

CREATE TABLE schedule_occurrences (
    id VARCHAR(50) DEFAULT nanoid('occ_') PRIMARY KEY,
    schedule_id VARCHAR(50) NOT NULL REFERENCES schedules(id) ON DELETE CASCADE,
    occurrence_start_date TIMESTAMPTZ NOT NULL,
    occurrence_start_time timetz, -- Start time of this specific occurrence
    occurrence_end_date TIMESTAMPTZ, -- End date of this specific occurrence
    occurrence_end_time timetz, -- End time of this specific occurrence
    status occurrence_status_enum NOT NULL DEFAULT 'scheduled',
    reason TEXT, -- Reason for cancellation (e.g., 'missed schedule')
    latitude double precision,
    longitude double precision,
    address text,
    city VARCHAR(100),
    region VARCHAR(100),
    state VARCHAR(100),
    postcode VARCHAR(20),
    country VARCHAR(100),
    timezone VARCHAR(50),
    gmap_iframe TEXT,
    check_in_time TIMESTAMPTZ,
    check_out_time TIMESTAMPTZ,
    check_in_latitude DOUBLE PRECISION,
    check_in_longitude DOUBLE PRECISION,
    check_out_latitude DOUBLE PRECISION,
    check_out_longitude DOUBLE PRECISION,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    CONSTRAINT valid_occurrence_date_range CHECK (
        (occurrence_end_date IS NULL OR occurrence_end_date >= occurrence_start_date)
    ),
    CONSTRAINT valid_occurrence_time_range CHECK (
        (occurrence_end_time IS NULL OR occurrence_start_time IS NULL) OR
        (occurrence_end_time >= occurrence_start_time)
    ),
    CONSTRAINT valid_check_in_out_time CHECK (
            (check_out_time IS NULL OR check_in_time IS NULL) OR
            (check_out_time >= check_in_time)
    ),
    CONSTRAINT valid_check_in_location CHECK (
        (check_in_latitude IS NULL OR check_in_longitude IS NULL) OR
        (check_in_latitude BETWEEN -90 AND 90 AND check_in_longitude BETWEEN -180 AND 180)
    ),
    CONSTRAINT valid_check_out_location CHECK (
        (check_out_latitude IS NULL OR check_out_longitude IS NULL) OR
        (check_out_latitude BETWEEN -90 AND 90 AND check_out_longitude BETWEEN -180 AND 180)
    )
);


CREATE INDEX idx_occurrences_schedule_id ON schedule_occurrences(schedule_id);
CREATE INDEX idx_occurrences_status ON schedule_occurrences(status);
CREATE INDEX idx_schedule_occurrences_status_schedule_id ON schedule_occurrences (status, schedule_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_schedule_occurrences_start_date ON public.schedule_occurrences (occurrence_start_date) WHERE deleted_at IS NULL;
CREATE INDEX idx_occurrences_occurrence_date_status ON schedule_occurrences((occurrence_start_date::timestamptz), status);  -- For today-based queries
CREATE INDEX idx_schedules_timezone ON public.schedules (timezone) WHERE deleted_at IS NULL;

-- schedule_occurrences_events
DROP TYPE IF EXISTS check_type_enum;
CREATE TYPE check_type_enum AS ENUM ('check_in', 'check_out', 'cancel');

CREATE TABLE schedule_occurrences_events (
    id VARCHAR(50) DEFAULT nanoid('chk_') PRIMARY KEY,
    occurrence_id VARCHAR(50) NOT NULL REFERENCES schedule_occurrences(id) ON DELETE CASCADE,
    schedule_id VARCHAR(50) NOT NULL REFERENCES schedules(id) ON DELETE CASCADE,
    check_type check_type_enum NOT NULL,
    check_time TIMESTAMPTZ NOT NULL,
    latitude DOUBLE PRECISION,
    longitude DOUBLE PRECISION,
    address TEXT,
    city VARCHAR(100),
    region VARCHAR(100),
    state VARCHAR(100),
    postcode VARCHAR(20),
    country VARCHAR(100),
    timezone VARCHAR(50),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT valid_check_location CHECK (
        (latitude IS NULL OR longitude IS NULL) OR
        (latitude BETWEEN -90 AND 90 AND longitude BETWEEN -180 AND 180)
    )
);

CREATE INDEX idx_schedule_occurrences_events_occurrence_id ON schedule_occurrences_events(occurrence_id, check_time DESC);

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
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE schedule_events;
DROP TABLE schedule_occurrences_events;
DROP TABLE schedule_occurrences;
DROP TABLE tasks;
DROP TABLE schedules;
DROP TABLE users;

-- +goose StatementEnd
