-- +goose Up
ALTER TABLE devices
    ADD COLUMN lock_asked_at timestamptz,
    ADD COLUMN lock_asked_by text NOT NULL DEFAULT '',
    ADD COLUMN lock_answered_at timestamptz,
    ADD COLUMN app_is_locked boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE devices
    DROP COLUMN app_is_locked,
    DROP COLUMN lock_answered_at,
    DROP COLUMN lock_asked_by,
    DROP COLUMN lock_asked_at;
