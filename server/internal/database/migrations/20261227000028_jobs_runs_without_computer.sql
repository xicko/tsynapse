-- +goose Up
ALTER TABLE job_runs ADD COLUMN was_away boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE job_runs DROP COLUMN was_away;
