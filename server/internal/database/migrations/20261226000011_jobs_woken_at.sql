-- +goose Up
ALTER TABLE job_runs ADD COLUMN woken_at timestamptz;

-- +goose Down
ALTER TABLE job_runs DROP COLUMN woken_at;
