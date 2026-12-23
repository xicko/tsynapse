-- +goose Up
ALTER TABLE notifications
    ADD COLUMN shown_as text NOT NULL DEFAULT '',
    ADD COLUMN silent boolean NOT NULL DEFAULT false,
    ADD COLUMN dismissed_at timestamptz;

CREATE INDEX notifications_shown_as_idx ON notifications (device_id, shown_as, id)
    WHERE shown_as <> '' AND dismissed_at IS NULL;

-- +goose Down
DROP INDEX notifications_shown_as_idx;
ALTER TABLE notifications
    DROP COLUMN shown_as,
    DROP COLUMN silent,
    DROP COLUMN dismissed_at;
