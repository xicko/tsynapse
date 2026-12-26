-- +goose Up
ALTER TABLE job_runs ADD COLUMN deliveries jsonb;

-- +goose Down
ALTER TABLE job_runs DROP COLUMN deliveries;
