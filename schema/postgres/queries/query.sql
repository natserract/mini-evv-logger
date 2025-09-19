-- name: UpdateTaskStatus :one
SELECT * FROM update_task_with_user(
   sqlc.arg('task_id'),
   sqlc.arg('user_id'),
   sqlc.arg('status'),
   sqlc.narg('notes'),
   sqlc.narg('completed_at'),
   sqlc.narg('cancelled_at')
);

-- name: GetCurrentUser :one
SELECT
    id,
    name,
    username,
    email,
    avatar_url,
    phone_number,
    whatsapp_number,
    created_at,
    updated_at
FROM users
LIMIT 1;

-- name: GetMissedSchedules :many
SELECT
    so.id AS occurrence_id,
    so.schedule_id,
    ((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone AS occurrence_start,
    ((so.occurrence_end_date AT TIME ZONE s.timezone)::date + (so.occurrence_end_time::time)) AT TIME ZONE s.timezone AS occurrence_end,
    so.occurrence_start_time::text as occurrence_start_time,
    so.occurrence_end_time::text as occurrence_end_time,
    so.status,
    so.reason,
    s.user_id,
    s.name,
    s.type,
    s.level,
    s.gmap_iframe,
    s.latitude,
    s.longitude,
    s.timezone,
    s.address,
    s.city,
    s.region,
    s.state,
    s.postcode,
    s.country
FROM
    schedule_occurrences so
INNER JOIN
    schedules s ON so.schedule_id = s.id
WHERE
    so.status = 'scheduled'
    AND s.user_id = sqlc.arg('user_id')
    AND s."type" = sqlc.arg('type')
    AND ((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone < CURRENT_TIMESTAMP
    AND so.deleted_at IS NULL
    AND s.deleted_at IS NULL
ORDER BY
    occurrence_start ASC;

-- name: CountMissedSchedules :one
SELECT
    COUNT(*) AS missed_schedules_count
FROM
    schedule_occurrences so
INNER JOIN
    schedules s ON so.schedule_id = s.id
WHERE
    so.status = 'scheduled'
    AND s.user_id = sqlc.arg('user_id')
    AND s."type" = sqlc.arg('type')
    AND ((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone < CURRENT_TIMESTAMP
    AND so.deleted_at IS NULL
    AND s.deleted_at IS NULL;

-- name: GetUpcomingTodaySchedules :many
SELECT
    so.id AS occurrence_id,
    so.schedule_id,
    ((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone AS occurrence_start,
    ((so.occurrence_end_date AT TIME ZONE s.timezone)::date + (so.occurrence_end_time::time)) AT TIME ZONE s.timezone AS occurrence_end,
    so.occurrence_start_time::text as occurrence_start_time,
    so.occurrence_end_time::text as occurrence_end_time,
    so.status,
    so.reason,
    s.user_id,
    s.name,
    s.type,
    s.level,
    s.gmap_iframe,
    s.latitude,
    s.longitude,
    s.timezone,
    s.address,
    s.city,
    s.region,
    s.state,
    s.postcode,
    s.country
FROM
    schedule_occurrences so
INNER JOIN
    schedules s ON so.schedule_id = s.id
WHERE
    so.status = 'scheduled'
    AND s.user_id = sqlc.arg('user_id')
    AND s."type" = sqlc.arg('type')
    AND ((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone >= CURRENT_TIMESTAMP
    AND (((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone AT TIME ZONE s.timezone)::date = (CURRENT_TIMESTAMP AT TIME ZONE s.timezone)::date
    AND so.deleted_at IS NULL
    AND s.deleted_at IS NULL
ORDER BY
    occurrence_start ASC;

-- name: CountUpcomingTodaySchedules :one
SELECT
    COUNT(*) AS upcoming_schedules_count
FROM
    schedule_occurrences so
INNER JOIN
    schedules s ON so.schedule_id = s.id
WHERE
    so.status = 'scheduled'
    AND s.user_id = sqlc.arg('user_id')
    AND s."type" = sqlc.arg('type')
    AND ((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone >= CURRENT_TIMESTAMP
    AND (((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone AT TIME ZONE s.timezone)::date = (CURRENT_TIMESTAMP AT TIME ZONE s.timezone)::date
    AND so.deleted_at IS NULL
    AND s.deleted_at IS NULL;

-- name: GetTodayCompletedSchedules :many
SELECT
    so.id AS occurrence_id,
    so.schedule_id,
    ((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone AS occurrence_start,
    ((so.occurrence_end_date AT TIME ZONE s.timezone)::date + (so.occurrence_end_time::time)) AT TIME ZONE s.timezone AS occurrence_end,
    so.occurrence_start_time::text as occurrence_start_time,
    so.occurrence_end_time::text as occurrence_end_time,
    so.status,
    so.reason,
    s.user_id,
    s.name,
    s.type,
    s.level,
    s.gmap_iframe,
    s.latitude,
    s.longitude,
    s.timezone,
    s.address,
    s.city,
    s.region,
    s.state,
    s.postcode,
    s.country
FROM
    schedule_occurrences so
INNER JOIN
    schedules s ON so.schedule_id = s.id
WHERE
    so.status = 'completed'
    AND s.user_id = sqlc.arg('user_id')
    AND s."type" = sqlc.arg('type')
    AND (((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone AT TIME ZONE s.timezone)::date = (CURRENT_TIMESTAMP AT TIME ZONE s.timezone)::date
    AND so.deleted_at IS NULL
    AND s.deleted_at IS NULL
ORDER BY
    occurrence_start ASC;

-- name: CountTodayCompletedSchedules :one
SELECT
    COUNT(*) AS completed_schedules_count
FROM
    schedule_occurrences so
INNER JOIN
    schedules s ON so.schedule_id = s.id
WHERE
    so.status = 'completed'
    AND s.user_id = sqlc.arg('user_id')
    AND s."type" = sqlc.arg('type')
    AND (((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone AT TIME ZONE s.timezone)::date = (CURRENT_TIMESTAMP AT TIME ZONE s.timezone)::date
    AND so.deleted_at IS NULL
    AND s.deleted_at IS NULL;

-- name: MarkMissedOccurances :many
WITH candidate_occurrences AS (
    SELECT so.id, so.schedule_id
    FROM schedule_occurrences so
    JOIN schedules s ON so.schedule_id = s.id
    WHERE
        so.status = 'scheduled'
        AND so.deleted_at IS NULL
        AND s.deleted_at IS NULL
        AND ((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone
            + (s.grace_period * INTERVAL '1 minute') < CURRENT_TIMESTAMP
    ORDER BY so.id
    LIMIT $1 OFFSET $2 -- batch size
),
updated_occurrences AS (
    UPDATE schedule_occurrences so
    SET
        status = 'missed',
        updated_at = CURRENT_TIMESTAMP
    FROM candidate_occurrences c
    WHERE so.id = c.id
    RETURNING so.id, so.schedule_id
),
update_one_time as (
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
        AND s.deleted_at IS NULL
        AND so.id IN (SELECT id FROM updated_occurrences)
    RETURNING s.id
),
update_periodic as (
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
        )
        AND s.id IN (SELECT schedule_id FROM updated_occurrences)
    RETURNING s.id
)
SELECT id FROM update_one_time
UNION
SELECT id FROM update_periodic;

-- name: GetAllSchedules :many
SELECT
    so.id AS occurrence_id,
    so.schedule_id,
    ((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone AS occurrence_start,
    ((so.occurrence_end_date AT TIME ZONE s.timezone)::date + (so.occurrence_end_time::time)) AT TIME ZONE s.timezone AS occurrence_end,
    so.occurrence_start_time::text as occurrence_start_time,
    so.occurrence_end_time::text as occurrence_end_time,
    so.status,
    so.reason,
    s.user_id,
    s.name,
    s.type,
    s.level,
    s.gmap_iframe,
    s.latitude,
    s.longitude,
    s.timezone,
    s.address,
    s.city,
    s.region,
    s.state,
    s.postcode,
    s.country
FROM
    schedule_occurrences so
INNER JOIN
    schedules s ON so.schedule_id = s.id
WHERE
    s.user_id = sqlc.arg('user_id')
    AND s."type" = sqlc.arg('type')
    AND (
        sqlc.narg('by_today')::boolean IS NULL OR sqlc.narg('by_today')::boolean = FALSE
        OR (
            ((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone >= CURRENT_TIMESTAMP
            AND (((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone)::date = (CURRENT_TIMESTAMP AT TIME ZONE s.timezone)::date
        )
    )
    AND so.deleted_at IS NULL
    AND s.deleted_at IS NULL
ORDER BY
    occurrence_start ASC;

-- name: GetSchedule :one
SELECT
    so.id AS occurrence_id,
    so.schedule_id,
    ((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone AS occurrence_start,
    ((so.occurrence_end_date AT TIME ZONE s.timezone)::date + (so.occurrence_end_time::time)) AT TIME ZONE s.timezone AS occurrence_end,
    so.occurrence_start_time::text as occurrence_start_time,
    so.occurrence_end_time::text as occurrence_end_time,
    so.status,
    so.reason,
    s.user_id,
    s.name,
    s.type,
    s.level,
    s.gmap_iframe,
    s.latitude,
    s.longitude,
    s.timezone,
    s.address,
    s.city,
    s.region,
    s.state,
    s.postcode,
    s.country
FROM
    schedule_occurrences so
INNER JOIN
    schedules s ON so.schedule_id = s.id
WHERE
    s.user_id = sqlc.arg('user_id')
    AND s.id = sqlc.arg('schedule_id')
    AND s."type" = sqlc.arg('type')
    AND so.deleted_at IS NULL
    AND s.deleted_at IS NULL;

-- name: GetAllTasksByScheduleID :many
SELECT id, schedule_id, name, description, status, completed_at, cancelled_at, notes, created_at, updated_at
FROM tasks
WHERE schedule_id = $1
    AND deleted_at IS NULL
ORDER BY created_at ASC;

-- name: GetTask :one
SELECT id, schedule_id, name, description, status, completed_at, cancelled_at, notes, created_at, updated_at
FROM tasks
WHERE id = $1
    AND deleted_at IS NULL
ORDER BY created_at ASC;
