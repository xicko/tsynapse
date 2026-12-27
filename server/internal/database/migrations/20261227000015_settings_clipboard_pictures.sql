-- +goose Up
ALTER TABLE settings ADD COLUMN clipboard_pictures boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE settings DROP COLUMN clipboard_pictures;
