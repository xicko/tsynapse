-- +goose Up
CREATE TABLE recent_notifications (
    fingerprint bytea PRIMARY KEY,
    stored_at timestamptz NOT NULL
);

DROP INDEX notifications_fingerprint_idx;
ALTER TABLE notifications DROP COLUMN fingerprint;

-- +goose Down
ALTER TABLE notifications ADD COLUMN fingerprint bytea NOT NULL DEFAULT '';
ALTER TABLE notifications ALTER COLUMN fingerprint DROP DEFAULT;
CREATE INDEX notifications_fingerprint_idx ON notifications (fingerprint, created_at DESC);

DROP TABLE recent_notifications;
