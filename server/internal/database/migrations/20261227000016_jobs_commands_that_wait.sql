-- +goose Up
ALTER TABLE job_runs
    ADD COLUMN asked_at timestamptz,
    ADD COLUMN waits_in bigint;

-- +goose Down
ALTER TABLE job_runs
    DROP COLUMN waits_in,
    DROP COLUMN asked_at;
