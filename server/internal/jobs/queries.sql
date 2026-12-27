-- name: ListJobs :many
SELECT * FROM jobs WHERE id < sqlc.arg('before') ORDER BY id DESC LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListJobNames :many
SELECT id, name FROM jobs ORDER BY id DESC LIMIT sqlc.arg('row_limit')::bigint;

-- name: ListEnabledJobs :many
SELECT id, schedule, time_zone FROM jobs WHERE enabled AND kind <> 'agent_prompt' AND schedule <> '' AND (kind <> 'command' OR allowed_at IS NOT NULL);

-- name: ListEnabledJobsWithLastTime :many
SELECT jobs.id, jobs.schedule, jobs.time_zone, greatest(jobs.updated_at, (
    SELECT max(coalesce(run.last_started_at, run.started_at)) FROM job_runs AS run
    WHERE run.job_id = jobs.id AND run.trigger = 'schedule'
))::timestamptz AS handled_at
FROM jobs WHERE enabled AND kind <> 'agent_prompt' AND schedule <> '' AND (kind <> 'command' OR allowed_at IS NOT NULL);

-- name: GetJob :one
SELECT * FROM jobs WHERE id = $1;

-- name: GetJobForRun :one
SELECT * FROM jobs WHERE id = $1 FOR SHARE;

-- name: GetJobForUpdate :one
SELECT * FROM jobs WHERE id = $1 FOR UPDATE;

-- name: CreateJob :one
INSERT INTO jobs (
    name, kind, schedule, time_zone, parameters, enabled, created_at, updated_at,
    run_at, due_at, ends_at, most_runs, created_by, login, tags, allowed_at, allowed_by
) VALUES (
    sqlc.arg('name'), sqlc.arg('kind'), sqlc.arg('schedule'), sqlc.arg('time_zone'),
    sqlc.arg('parameters'), sqlc.arg('enabled'), sqlc.arg('at'), sqlc.arg('at'),
    sqlc.narg('run_at'), sqlc.narg('due_at'), sqlc.narg('ends_at'), sqlc.narg('most_runs'),
    sqlc.arg('created_by'), sqlc.arg('login'), coalesce(sqlc.arg('tags')::text[], '{}'),
    sqlc.narg('allowed_at'), sqlc.arg('allowed_by')
)
RETURNING *;

-- name: CountJobs :one
SELECT count(*) FROM jobs WHERE over = '';

-- name: UpdateJob :one
UPDATE jobs
SET name = sqlc.arg('name'),
    schedule = sqlc.arg('schedule'),
    time_zone = sqlc.arg('time_zone'),
    healthy = CASE WHEN parameters = sqlc.arg('parameters') THEN healthy END,
    parameters = sqlc.arg('parameters'),
    enabled = sqlc.arg('enabled'),
    updated_at = sqlc.arg('at'),
    run_at = sqlc.narg('run_at'),
    due_at = sqlc.narg('due_at'),
    ends_at = sqlc.narg('ends_at'),
    most_runs = sqlc.narg('most_runs'),
    runs_made = CASE WHEN sqlc.arg('begins_anew')::boolean THEN 0 ELSE runs_made END,
    failures_in_row = CASE WHEN sqlc.arg('begins_anew')::boolean THEN 0 ELSE failures_in_row END,
    over = CASE WHEN sqlc.arg('begins_anew')::boolean THEN '' ELSE over END,
    over_at = CASE WHEN sqlc.arg('begins_anew')::boolean THEN NULL ELSE over_at END,
    created_by = sqlc.arg('created_by'),
    login = sqlc.arg('login'),
    tags = coalesce(sqlc.arg('tags')::text[], '{}'),
    allowed_at = sqlc.narg('allowed_at'),
    allowed_by = sqlc.arg('allowed_by')
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: AllowJob :one
UPDATE jobs
SET allowed_at = sqlc.arg('at')::timestamptz, allowed_by = sqlc.arg('allowed_by'), created_by = sqlc.arg('created_by'), login = sqlc.arg('login'), tags = '{}'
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
INSERT INTO job_runs (job_id, trigger, started_by, started_by_texts, status, started_at)
VALUES (sqlc.arg('job_id'), sqlc.arg('trigger'), sqlc.arg('started_by'), sqlc.arg('started_by_texts'), 'running', sqlc.arg('at'))
RETURNING *;

-- name: FoldRuns :exec
WITH leaving AS (
    SELECT * FROM job_runs
    WHERE job_id = sqlc.arg('job_id')
    ORDER BY id DESC
    OFFSET sqlc.arg('newest') LIMIT 2
), repeated AS (
    SELECT later.id AS later_id, earlier.id AS earlier_id, later.run_count, later.started_by_texts,
        coalesce(later.last_started_at, later.started_at) AS last_started_at
    FROM leaving AS later
    JOIN leaving AS earlier ON earlier.id < later.id
    WHERE later.status <> 'running'
      AND (earlier.trigger, earlier.started_by, earlier.status, earlier.message) = (later.trigger, later.started_by, later.status, later.message)
), removed AS (
    DELETE FROM job_runs USING repeated
    WHERE job_runs.job_id = sqlc.arg('job_id') AND job_runs.id = repeated.later_id
)
UPDATE job_runs
SET run_count = job_runs.run_count + repeated.run_count, last_started_at = repeated.last_started_at, started_by_texts = repeated.started_by_texts, session_id = '', deliveries = NULL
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

-- name: NoteRunDeliveries :execrows
UPDATE job_runs SET deliveries = coalesce(deliveries, '{}') || sqlc.arg('deliveries')::jsonb
WHERE job_id = sqlc.arg('job_id') AND id = sqlc.arg('id') AND run_count = 1;

-- name: FinishRun :execrows
UPDATE job_runs
SET status = sqlc.arg('status'), message = sqlc.arg('message'), finished_at = sqlc.arg('at')::timestamptz, was_away = sqlc.arg('was_away')
WHERE job_id = sqlc.arg('job_id') AND id = sqlc.arg('id') AND status = 'running';

-- name: StoreExitCode :exec
UPDATE job_runs SET exit_code = sqlc.arg('exit_code')::bigint WHERE job_id = sqlc.arg('job_id') AND id = sqlc.arg('id');

-- name: StoreOutput :exec
INSERT INTO job_outputs (job_id, run_id, text, left_out)
VALUES (sqlc.arg('job_id'), sqlc.arg('run_id'), sqlc.arg('text'), sqlc.arg('left_out'));

-- name: TrimOutputs :exec
DELETE FROM job_outputs AS old
WHERE old.job_id = sqlc.arg('job_id') AND old.run_id <= (
    SELECT kept.run_id FROM job_outputs AS kept
    WHERE kept.job_id = sqlc.arg('job_id')
    ORDER BY kept.run_id DESC
    OFFSET sqlc.arg('keep') LIMIT 1
);

-- name: ListKeptOutputs :many
SELECT run_id FROM job_outputs
WHERE job_id = ANY(sqlc.arg('job_ids')::uuid[]) AND run_id = ANY(sqlc.arg('run_ids')::uuid[]);

-- name: GetOutput :one
SELECT text, left_out FROM job_outputs WHERE job_id = sqlc.arg('job_id') AND run_id = sqlc.arg('run_id');

-- name: FailRunningRuns :many
UPDATE job_runs
SET status = 'failed', message = sqlc.arg('message'), finished_at = sqlc.arg('at')::timestamptz
WHERE status = 'running' AND wait_until IS NULL AND job_id = coalesce(sqlc.narg('job_id'), job_id)
    AND job_id IN (SELECT id FROM jobs WHERE kind <> 'agent_prompt')
RETURNING job_id;

-- name: ListDuePrompts :many
SELECT id FROM jobs WHERE enabled AND due_at <= sqlc.arg('now')::timestamptz ORDER BY due_at;

-- name: NextDuePrompt :one
SELECT due_at FROM jobs WHERE enabled AND due_at IS NOT NULL ORDER BY due_at LIMIT 1;

-- name: SetJobDue :exec
UPDATE jobs SET due_at = sqlc.narg('due_at') WHERE id = sqlc.arg('id');

-- name: ListOpenPromptRuns :many
SELECT job_runs.* FROM job_runs
JOIN jobs ON jobs.id = job_runs.job_id
WHERE job_runs.status = 'running' AND jobs.kind = 'agent_prompt'
ORDER BY job_runs.id;

-- name: GetOpenRun :one
SELECT * FROM job_runs WHERE job_id = $1 AND status = 'running';

-- name: StartPromptRun :one
INSERT INTO job_runs (job_id, trigger, started_by, started_by_texts, status, started_at, wait_until)
VALUES (sqlc.arg('job_id'), sqlc.arg('trigger'), sqlc.arg('started_by'), sqlc.arg('started_by_texts'), 'running', sqlc.arg('at'), sqlc.arg('wait_until')::timestamptz)
RETURNING *;

-- name: NoteRunProgress :execrows
UPDATE job_runs SET session_id = sqlc.arg('session_id'), message = sqlc.arg('message')
WHERE job_id = sqlc.arg('job_id') AND id = sqlc.arg('id') AND status = 'running'
    AND (session_id, message) <> (sqlc.arg('session_id'), sqlc.arg('message'));

-- name: NoteRunWoken :exec
UPDATE job_runs SET woken_at = sqlc.arg('at')::timestamptz
WHERE job_id = sqlc.arg('job_id') AND id = sqlc.arg('id') AND status = 'running';

-- name: FinishPromptRun :execrows
UPDATE job_runs
SET status = sqlc.arg('status'), message = sqlc.arg('message'), session_id = sqlc.arg('session_id'), finished_at = sqlc.arg('at')::timestamptz
WHERE job_id = sqlc.arg('job_id') AND id = sqlc.arg('id') AND status = 'running';

-- name: SettleJob :exec
UPDATE jobs
SET runs_made = sqlc.arg('runs_made'),
    failures_in_row = sqlc.arg('failures_in_row'),
    parameters = sqlc.arg('parameters'),
    over = sqlc.arg('over'),
    over_at = CASE WHEN sqlc.arg('over') <> '' THEN sqlc.arg('at')::timestamptz END,
    enabled = enabled AND sqlc.arg('over') = '',
    due_at = CASE WHEN sqlc.arg('over') = '' THEN due_at END
WHERE id = sqlc.arg('id');

-- name: DeleteDoneJobs :many
DELETE FROM jobs WHERE over = 'done' AND over_at < sqlc.arg('before') RETURNING id;


-- name: GetOpenPromptRun :one
SELECT job_runs.* FROM job_runs
JOIN jobs ON jobs.id = job_runs.job_id
WHERE job_runs.job_id = $1 AND job_runs.status = 'running' AND jobs.kind = 'agent_prompt';

-- name: GetWaitingRun :one
SELECT * FROM job_runs WHERE job_id = $1 AND status = 'running' AND waits_in IS NOT NULL AND wait_until IS NOT NULL;

-- name: ListWaitingRuns :many
SELECT job_runs.job_id, job_runs.id, job_runs.started_at, job_runs.wait_until::timestamptz AS wait_until, job_runs.asked_at,
    (jobs.parameters -> 'command' ->> 'nodeId')::text AS node_id
FROM job_runs
JOIN jobs ON jobs.id = job_runs.job_id
WHERE job_runs.status = 'running' AND job_runs.waits_in IS NOT NULL AND job_runs.wait_until IS NOT NULL
ORDER BY job_runs.wait_until;

-- name: LetRunWait :execrows
UPDATE job_runs
SET wait_until = sqlc.arg('wait_until')::timestamptz, asked_at = NULL, message = sqlc.arg('message'),
    waits_in = (SELECT oid::bigint FROM pg_catalog.pg_database WHERE datname = current_database())
WHERE job_id = sqlc.arg('job_id') AND job_runs.id = sqlc.arg('id') AND status = 'running'
    AND EXISTS (SELECT 1 FROM jobs WHERE jobs.id = job_runs.job_id AND jobs.parameters = sqlc.arg('parameters'));

-- name: BeginWaitingRun :execrows
UPDATE job_runs SET wait_until = NULL, asked_at = NULL, message = ''
WHERE job_id = sqlc.arg('job_id') AND id = sqlc.arg('id') AND status = 'running' AND wait_until > sqlc.arg('at')::timestamptz;

-- name: AskForWaitingRun :execrows
UPDATE job_runs SET asked_at = sqlc.arg('at')::timestamptz, message = sqlc.arg('message')
WHERE job_id = sqlc.arg('job_id') AND id = sqlc.arg('id') AND status = 'running' AND wait_until > sqlc.arg('at')::timestamptz AND asked_at IS NULL;

-- name: EndWaitingRun :execrows
UPDATE job_runs
SET status = sqlc.arg('status'), message = sqlc.arg('message'), finished_at = sqlc.arg('at')::timestamptz, wait_until = NULL, asked_at = NULL,
    was_away = sqlc.arg('status') = 'failed' AND asked_at IS NULL
WHERE job_id = sqlc.arg('job_id') AND id = sqlc.arg('id') AND status = 'running' AND waits_in IS NOT NULL AND wait_until IS NOT NULL;

-- name: EndWaitsOfAnotherDatabase :many
UPDATE job_runs
SET status = 'failed', message = sqlc.arg('message'), finished_at = sqlc.arg('at')::timestamptz, wait_until = NULL, asked_at = NULL
WHERE status = 'running' AND wait_until IS NOT NULL
    AND waits_in <> (SELECT oid::bigint FROM pg_catalog.pg_database WHERE datname = current_database())
RETURNING job_id;
