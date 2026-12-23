-- +goose Up
ALTER TABLE terminals ADD COLUMN device_id text NOT NULL DEFAULT '';

-- +goose Down
DELETE FROM terminals WHERE device_id <> '';
ALTER TABLE terminals DROP COLUMN device_id;
