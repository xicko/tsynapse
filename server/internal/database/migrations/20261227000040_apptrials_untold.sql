-- +goose Up
ALTER TABLE app_trials ADD COLUMN untold boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE app_trials DROP COLUMN untold;
