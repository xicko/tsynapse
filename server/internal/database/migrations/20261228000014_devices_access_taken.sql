-- +goose Up
ALTER TABLE devices
    ADD COLUMN access_taken_at timestamptz,
    ADD COLUMN access_taken_by text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE devices
    DROP COLUMN access_taken_by,
    DROP COLUMN access_taken_at;
