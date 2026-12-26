-- +goose Up
ALTER TABLE security_events
    ADD COLUMN service text NOT NULL DEFAULT '',
    ADD COLUMN address text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE security_events
    DROP COLUMN address,
    DROP COLUMN service;
