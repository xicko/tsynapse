-- +goose Up
ALTER TABLE job_runs
    ADD COLUMN run_count integer NOT NULL DEFAULT 1 CHECK (run_count > 0),
    ADD COLUMN last_started_at timestamptz;

ALTER TABLE job_runs DROP CONSTRAINT job_runs_pkey;
ALTER TABLE job_runs ADD CONSTRAINT job_runs_pkey PRIMARY KEY (job_id, id);
DROP INDEX job_runs_job_idx;

CREATE TEMPORARY TABLE repeated_runs ON COMMIT DROP AS
WITH placed AS (
    SELECT id, job_id, trigger, status, message, started_at, row_number() OVER (PARTITION BY job_id ORDER BY id DESC) AS place
    FROM job_runs
), grouped AS (
    SELECT id, job_id, trigger, status, message, started_at,
        row_number() OVER (PARTITION BY job_id ORDER BY id)
            - row_number() OVER (PARTITION BY job_id, trigger, status, message ORDER BY id) AS stretch
    FROM placed
    WHERE place > 50 AND status <> 'running'
)
SELECT id, job_id,
    first_value(id) OVER same AS first_id,
    count(*) OVER same AS run_count,
    last_value(started_at) OVER same AS last_started_at
FROM grouped
WINDOW same AS (
    PARTITION BY job_id, trigger, status, message, stretch ORDER BY id ROWS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING
);

UPDATE job_runs
SET run_count = repeated_runs.run_count, last_started_at = repeated_runs.last_started_at
FROM repeated_runs
WHERE job_runs.job_id = repeated_runs.job_id
    AND job_runs.id = repeated_runs.id
    AND repeated_runs.id = repeated_runs.first_id
    AND repeated_runs.run_count > 1;

DELETE FROM job_runs
USING repeated_runs
WHERE job_runs.job_id = repeated_runs.job_id
    AND job_runs.id = repeated_runs.id
    AND repeated_runs.id <> repeated_runs.first_id;

-- +goose Down
CREATE INDEX job_runs_job_idx ON job_runs (job_id, id DESC);
ALTER TABLE job_runs DROP CONSTRAINT job_runs_pkey;
ALTER TABLE job_runs ADD CONSTRAINT job_runs_pkey PRIMARY KEY (id);

ALTER TABLE job_runs
    DROP COLUMN last_started_at,
    DROP COLUMN run_count;
