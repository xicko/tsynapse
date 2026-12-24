-- name: ListJobs :many
SELECT * FROM jobs WHERE id < sqlc.arg('before') ORDER BY id DESC LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListEnabledJobs :many
SELECT id, schedule, time_zone FROM jobs WHERE enabled;

-- name: GetJob :one
SELECT * FROM jobs WHERE id = $1;

-- name: GetJobForRun :one
SELECT * FROM jobs WHERE id = $1 FOR SHARE;

-- name: GetJobForUpdate :one
SELECT * FROM jobs WHERE id = $1 FOR UPDATE;

-- name: CreateJob :one
INSERT INTO jobs (name, kind, schedule, time_zone, parameters, enabled, created_at, updated_at)
VALUES (
    sqlc.arg('name'), sqlc.arg('kind'), sqlc.arg('schedule'), sqlc.arg('time_zone'),
    sqlc.arg('parameters'), sqlc.arg('enabled'), sqlc.arg('at'), sqlc.arg('at')
)
RETURNING *;

-- name: CountJobs :one
SELECT count(*) FROM jobs;

-- name: UpdateJob :one
UPDATE jobs
SET name = sqlc.arg('name'),
    schedule = sqlc.arg('schedule'),
    time_zone = sqlc.arg('time_zone'),
    healthy = CASE WHEN parameters = sqlc.arg('parameters') THEN healthy END,
    parameters = sqlc.arg('parameters'),
    enabled = sqlc.arg('enabled'),
    updated_at = sqlc.arg('at')
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteJob :execrows
DELETE FROM jobs WHERE id = $1;

-- name: StoreHealth :exec
UPDATE jobs SET healthy = sqlc.arg('healthy')::boolean
WHERE id = sqlc.arg('id') AND parameters = sqlc.arg('parameters');

-- name: ListRuns :many
SELECT * FROM job_runs
WHERE job_id = sqlc.arg('job_id') AND id < sqlc.arg('before')
ORDER BY id DESC
LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListLastRuns :many
SELECT DISTINCT ON (job_id) * FROM job_runs
WHERE job_id = ANY(sqlc.arg('job_ids')::uuid[])
ORDER BY job_id DESC, id DESC;

-- name: StartRun :one
INSERT INTO job_runs (job_id, trigger, status, started_at)
VALUES (sqlc.arg('job_id'), sqlc.arg('trigger'), 'running', sqlc.arg('at'))
RETURNING *;

-- name: FoldRuns :exec
WITH leaving AS (
    SELECT * FROM job_runs
    WHERE job_id = sqlc.arg('job_id')
    ORDER BY id DESC
    OFFSET sqlc.arg('newest') LIMIT 2
), repeated AS (
    SELECT later.id AS later_id, earlier.id AS earlier_id, later.run_count,
        coalesce(later.last_started_at, later.started_at) AS last_started_at
    FROM leaving AS later
    JOIN leaving AS earlier ON earlier.id < later.id
    WHERE later.status <> 'running'
      AND (earlier.trigger, earlier.status, earlier.message) = (later.trigger, later.status, later.message)
), removed AS (
    DELETE FROM job_runs USING repeated
    WHERE job_runs.job_id = sqlc.arg('job_id') AND job_runs.id = repeated.later_id
)
UPDATE job_runs
SET run_count = job_runs.run_count + repeated.run_count, last_started_at = repeated.last_started_at
FROM repeated
WHERE job_runs.job_id = sqlc.arg('job_id') AND job_runs.id = repeated.earlier_id;

-- name: TrimRuns :exec
DELETE FROM job_runs AS old
WHERE old.job_id = sqlc.arg('job_id') AND old.status <> 'running' AND old.id <= (
    SELECT kept.id FROM job_runs AS kept
    WHERE kept.job_id = sqlc.arg('job_id')
    ORDER BY kept.id DESC
    OFFSET sqlc.arg('keep') LIMIT 1
);

-- name: FinishRun :execrows
UPDATE job_runs
SET status = sqlc.arg('status'), message = sqlc.arg('message'), finished_at = sqlc.arg('at')::timestamptz
WHERE job_id = sqlc.arg('job_id') AND id = sqlc.arg('id') AND status = 'running';

-- name: FailRunningRuns :many
UPDATE job_runs
SET status = 'failed', message = sqlc.arg('message'), finished_at = sqlc.arg('at')::timestamptz
WHERE status = 'running' AND job_id = coalesce(sqlc.narg('job_id'), job_id)
RETURNING job_id;
