-- +goose Up
ALTER TABLE device_facts ADD COLUMN receives_copies boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE device_facts DROP COLUMN receives_copies;
