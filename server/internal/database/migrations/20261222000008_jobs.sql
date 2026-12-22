-- +goose Up
CREATE TABLE jobs (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    name text NOT NULL UNIQUE CHECK (char_length(name) BETWEEN 1 AND 100),
    kind text NOT NULL CHECK (kind IN ('reminder', 'day_count', 'health_check')),
    schedule text NOT NULL,
    time_zone text NOT NULL DEFAULT 'UTC',
    parameters jsonb NOT NULL DEFAULT '{}',
    enabled boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE job_runs (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    job_id uuid NOT NULL REFERENCES jobs (id) ON DELETE CASCADE,
    trigger text NOT NULL CHECK (trigger IN ('schedule', 'manual')),
    status text NOT NULL CHECK (status IN ('running', 'succeeded', 'failed')),
    message text NOT NULL DEFAULT '',
    started_at timestamptz NOT NULL DEFAULT now(),
    finished_at timestamptz
);

CREATE INDEX job_runs_job_idx ON job_runs (job_id, id DESC);

-- +goose Down
DROP TABLE job_runs;
DROP TABLE jobs;
