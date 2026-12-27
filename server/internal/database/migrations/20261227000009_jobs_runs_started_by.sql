-- +goose Up
ALTER TABLE job_runs
    ADD COLUMN started_by text NOT NULL DEFAULT '',
    DROP CONSTRAINT job_runs_trigger_check,
    ADD CONSTRAINT job_runs_trigger_check CHECK (trigger IN ('schedule', 'manual', 'rule', 'tag'));

-- +goose Down
UPDATE job_runs SET trigger = 'manual' WHERE trigger IN ('rule', 'tag');

ALTER TABLE job_runs
    DROP COLUMN started_by,
    DROP CONSTRAINT job_runs_trigger_check,
    ADD CONSTRAINT job_runs_trigger_check CHECK (trigger IN ('schedule', 'manual'));
