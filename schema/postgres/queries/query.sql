-- name: UpdateTask :one
SELECT * FROM update_task_with_user(
   sqlc.arg('task_id'),
   sqlc.arg('user_id'),
   sqlc.arg('status'),
   sqlc.narg('notes'),
   sqlc.narg('completed_at'),
   sqlc.narg('cancelled_at')
);
