-- +goose Up
ALTER TABLE device_facts ADD COLUMN fetches_straight boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE device_facts DROP COLUMN fetches_straight;
