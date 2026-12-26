-- +goose Up
ALTER TABLE terminals ADD COLUMN request_key text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE terminals DROP COLUMN request_key;
