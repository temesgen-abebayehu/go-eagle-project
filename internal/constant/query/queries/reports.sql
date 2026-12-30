-- name: CreateReport :one
INSERT INTO reports (user_id, from_date, to_date, status)
VALUES (sqlc.arg(user_id)::uuid, sqlc.narg(from_date)::timestamptz, sqlc.narg(to_date)::timestamptz, sqlc.arg(status))
RETURNING id, user_id, from_date, to_date, status, result, error_message, created_at, updated_at;

-- name: GetReport :one
SELECT id, user_id, from_date, to_date, status, result, error_message, created_at, updated_at
FROM reports
WHERE id = sqlc.arg(id)::uuid
  AND user_id = sqlc.arg(user_id)::uuid;

-- name: MarkReportRunning :execrows
UPDATE reports
SET status = 'running', updated_at = NOW()
WHERE id = sqlc.arg(id)::uuid
  AND status = 'pending';

-- name: MarkReportCompleted :exec
UPDATE reports
SET status = 'completed', result = sqlc.arg(result)::jsonb, error_message = '', updated_at = NOW()
WHERE id = sqlc.arg(id)::uuid
  AND status = 'running';

-- name: MarkReportFailed :exec
UPDATE reports
SET status = 'failed', error_message = sqlc.arg(error_message), updated_at = NOW()
WHERE id = sqlc.arg(id)::uuid
  AND status IN ('pending', 'running');

-- name: MarkReportCancelled :exec
UPDATE reports
SET status = 'cancelled', error_message = sqlc.arg(error_message), updated_at = NOW()
WHERE id = sqlc.arg(id)::uuid
  AND status IN ('pending', 'running');
