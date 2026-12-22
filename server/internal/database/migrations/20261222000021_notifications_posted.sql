-- +goose Up
DELETE FROM recent_notifications;
ALTER TABLE recent_notifications ADD COLUMN posted_at timestamptz NOT NULL;

-- +goose Down
ALTER TABLE recent_notifications DROP COLUMN posted_at;
