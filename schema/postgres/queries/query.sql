-- name: UpdateTask :one
SELECT * FROM update_task_with_user(
   sqlc.arg('task_id'),
   sqlc.arg('user_id'),
   sqlc.arg('status'),
   sqlc.narg('notes'),
   sqlc.narg('completed_at'),
   sqlc.narg('cancelled_at')
);

-- name: GetMissedSchedules :many
SELECT
    so.id AS occurrence_id,
    so.schedule_id,
    ((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone AS occurrence_start,
    ((so.occurrence_end_date AT TIME ZONE s.timezone)::date + (so.occurrence_end_time::time)) AT TIME ZONE s.timezone AS occurrence_end,
    so.status,
    so.reason,
    s.user_id,
    s.name,
    s.type,
    s.level,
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
    AND ((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone < CURRENT_TIMESTAMP
    AND so.deleted_at IS NULL
    AND s.deleted_at IS NULL
ORDER BY
    occurrence_start ASC;

-- name: GetUpcomingTodaySchedules :many
SELECT
    so.id AS occurrence_id,
    so.schedule_id,
    ((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone AS occurrence_start,
    ((so.occurrence_end_date AT TIME ZONE s.timezone)::date + (so.occurrence_end_time::time)) AT TIME ZONE s.timezone AS occurrence_end,
    so.status,
    so.reason,
    s.user_id,
    s.name,
    s.type,
    s.level,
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
    AND ((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone >= CURRENT_TIMESTAMP
    AND (((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone AT TIME ZONE s.timezone)::date = (CURRENT_TIMESTAMP AT TIME ZONE s.timezone)::date
    AND so.deleted_at IS NULL
    AND s.deleted_at IS NULL
ORDER BY
    occurrence_start ASC;

-- name: GetTodayCompletedSchedules :many
SELECT
    so.id AS occurrence_id,
    so.schedule_id,
    ((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone AS occurrence_start,
    ((so.occurrence_end_date AT TIME ZONE s.timezone)::date + (so.occurrence_end_time::time)) AT TIME ZONE s.timezone AS occurrence_end,
    so.status,
    so.reason,
    s.user_id,
    s.name,
    s.type,
    s.level,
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
    AND (((so.occurrence_start_date AT TIME ZONE s.timezone)::date + (so.occurrence_start_time::time)) AT TIME ZONE s.timezone AT TIME ZONE s.timezone)::date = (CURRENT_TIMESTAMP AT TIME ZONE s.timezone)::date
    AND so.deleted_at IS NULL
    AND s.deleted_at IS NULL
ORDER BY
    occurrence_start ASC;

-- name: MarkMissedOccurances :exec
select * from mark_missed_occurrences();
