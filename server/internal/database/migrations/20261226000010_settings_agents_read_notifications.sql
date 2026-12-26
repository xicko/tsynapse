-- +goose Up
ALTER TABLE settings ADD COLUMN agents_read_notifications boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE settings DROP COLUMN agents_read_notifications;
