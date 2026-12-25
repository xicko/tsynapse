-- +goose Up
ALTER TABLE jobs DROP CONSTRAINT jobs_kind_check;
ALTER TABLE jobs ADD CONSTRAINT jobs_kind_check CHECK (kind IN ('reminder', 'day_count', 'health_check', 'agent_prompt'));

ALTER TABLE jobs DROP CONSTRAINT jobs_name_key;
CREATE UNIQUE INDEX jobs_name_idx ON jobs (name) WHERE kind <> 'agent_prompt';

ALTER TABLE jobs
    ADD COLUMN run_at timestamptz,
    ADD COLUMN due_at timestamptz,
    ADD COLUMN ends_at timestamptz,
    ADD COLUMN most_runs integer CHECK (most_runs > 0),
    ADD COLUMN runs_made integer NOT NULL DEFAULT 0,
    ADD COLUMN failures_in_row integer NOT NULL DEFAULT 0,
    ADD COLUMN over text NOT NULL DEFAULT '' CHECK (over IN ('', 'done', 'ended', 'runs', 'failures', 'gone')),
    ADD COLUMN over_at timestamptz,
    ADD COLUMN created_by text NOT NULL DEFAULT '',
    ADD COLUMN login text NOT NULL DEFAULT '',
    ADD COLUMN tags text[] NOT NULL DEFAULT '{}';

CREATE INDEX jobs_due_idx ON jobs (due_at) WHERE due_at IS NOT NULL;

ALTER TABLE job_runs DROP CONSTRAINT job_runs_status_check;
ALTER TABLE job_runs ADD CONSTRAINT job_runs_status_check CHECK (status IN ('running', 'succeeded', 'failed', 'skipped'));

ALTER TABLE job_runs
    ADD COLUMN session_id text NOT NULL DEFAULT '',
    ADD COLUMN wait_until timestamptz;

-- +goose Down
DELETE FROM jobs WHERE kind = 'agent_prompt';

ALTER TABLE job_runs
    DROP COLUMN wait_until,
    DROP COLUMN session_id;

ALTER TABLE job_runs DROP CONSTRAINT job_runs_status_check;
ALTER TABLE job_runs ADD CONSTRAINT job_runs_status_check CHECK (status IN ('running', 'succeeded', 'failed'));

DROP INDEX jobs_due_idx;

ALTER TABLE jobs
    DROP COLUMN tags,
    DROP COLUMN login,
    DROP COLUMN created_by,
    DROP COLUMN over_at,
    DROP COLUMN over,
    DROP COLUMN failures_in_row,
    DROP COLUMN runs_made,
    DROP COLUMN most_runs,
    DROP COLUMN ends_at,
    DROP COLUMN due_at,
    DROP COLUMN run_at;

DROP INDEX jobs_name_idx;
ALTER TABLE jobs ADD CONSTRAINT jobs_name_key UNIQUE (name);

ALTER TABLE jobs DROP CONSTRAINT jobs_kind_check;
ALTER TABLE jobs ADD CONSTRAINT jobs_kind_check CHECK (kind IN ('reminder', 'day_count', 'health_check'));
