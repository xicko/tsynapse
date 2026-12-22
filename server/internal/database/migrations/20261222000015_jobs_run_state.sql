-- +goose Up
ALTER TABLE jobs ADD COLUMN healthy boolean;

CREATE UNIQUE INDEX job_runs_running_idx ON job_runs (job_id) WHERE status = 'running';

-- +goose Down
DROP INDEX job_runs_running_idx;

ALTER TABLE jobs DROP COLUMN healthy;
