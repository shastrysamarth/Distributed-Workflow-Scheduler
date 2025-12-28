-- name: AcquireCronExecutionLock :one
INSERT INTO cron_execution_locks (schedule_id, execution_time, instance_id)
VALUES ($1, $2, $3)
ON CONFLICT (schedule_id, execution_time) 
DO NOTHING
RETURNING id, instance_id;

-- name: ReleaseCronExecutionLock :exec
DELETE FROM cron_execution_locks 
WHERE schedule_id = $1 AND execution_time = $2 AND instance_id = $3;

-- name: CleanupExpiredCronLocks :exec
DELETE FROM cron_execution_locks
WHERE execution_time < (CURRENT_TIMESTAMP - INTERVAL '1 hour');

-- name: ScheduleExists :one
SELECT EXISTS (
  SELECT 1 FROM schedules WHERE id = $1
);

-- name: GetScheduleById :one
SELECT * FROM schedules WHERE id = $1;

-- name: CountSchedules :one
SELECT COUNT(*) FROM schedules;

-- name: CountSchedulesByWorkflow :one
SELECT COUNT(*) FROM schedules WHERE workflow = $1;

-- name: CountActiveSchedules :one
SELECT COUNT(*) FROM schedules WHERE paused = false;

-- name: ListSchedules :many
SELECT * FROM schedules
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListSchedulesByWorkflow :many
SELECT * FROM schedules 
WHERE workflow = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListActiveSchedules :many
SELECT * FROM schedules 
WHERE paused = false
ORDER BY scheduled_start_time ASC
LIMIT $1 OFFSET $2;

-- name: ListSchedulesByStatus :many
SELECT * FROM schedules 
WHERE paused = $1
ORDER BY updated_at DESC
LIMIT $2 OFFSET $3;

-- name: CreateSchedule :one
INSERT INTO schedules (
  workflow,
  version,
  name,
  description,
  cron_expr,
  paused,
  start_delay,
  scheduled_start_time,
  scheduled_end_time,
  input
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING *;

-- name: UpdateSchedule :one
UPDATE schedules SET
  workflow = COALESCE($2, workflow),
  version = COALESCE($3, version),
  name = COALESCE($4, name),
  description = COALESCE($5, description),
  cron_expr = COALESCE($6, cron_expr),
  paused = COALESCE($7, paused),
  start_delay = COALESCE($8, start_delay),
  scheduled_start_time = COALESCE($9, scheduled_start_time),
  scheduled_end_time = COALESCE($10, scheduled_end_time),
  input = COALESCE($11, input),
  updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: DeleteSchedule :exec
DELETE FROM schedules WHERE id = $1;

-- name: PauseAllSchedules :exec
UPDATE schedules SET
  paused = true,
  updated_at = CURRENT_TIMESTAMP;

-- name: PauseSchedule :exec
UPDATE schedules SET
  paused = true,
  updated_at = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: ResumeAllSchedules :exec
UPDATE schedules SET
  paused = false,
  updated_at = CURRENT_TIMESTAMP;

-- name: ResumeSchedule :exec
UPDATE schedules SET
  paused = false,
  updated_at = CURRENT_TIMESTAMP
WHERE id = $1;