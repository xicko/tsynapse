-- +goose Up
ALTER TABLE job_runs ADD COLUMN started_by_texts jsonb NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE job_runs DROP COLUMN started_by_texts;
