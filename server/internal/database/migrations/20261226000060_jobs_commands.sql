-- +goose Up
ALTER TABLE jobs DROP CONSTRAINT jobs_kind_check;
ALTER TABLE jobs ADD CONSTRAINT jobs_kind_check CHECK (kind IN ('reminder', 'day_count', 'health_check', 'agent_prompt', 'command'));

ALTER TABLE jobs
    ADD COLUMN allowed_at timestamptz,
    ADD COLUMN allowed_by text NOT NULL DEFAULT '';

ALTER TABLE job_runs ADD COLUMN exit_code bigint;

CREATE TABLE job_outputs (
    job_id uuid NOT NULL,
    run_id uuid NOT NULL,
    text text NOT NULL,
    left_out bigint NOT NULL DEFAULT 0,
    PRIMARY KEY (job_id, run_id),
    FOREIGN KEY (job_id, run_id) REFERENCES job_runs (job_id, id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE job_outputs;

ALTER TABLE job_runs DROP COLUMN exit_code;

DELETE FROM jobs WHERE kind = 'command';

ALTER TABLE jobs
    DROP COLUMN allowed_by,
    DROP COLUMN allowed_at;

ALTER TABLE jobs DROP CONSTRAINT jobs_kind_check;
ALTER TABLE jobs ADD CONSTRAINT jobs_kind_check CHECK (kind IN ('reminder', 'day_count', 'health_check', 'agent_prompt'));
