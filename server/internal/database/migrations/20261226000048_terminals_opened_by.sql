-- +goose Up
ALTER TABLE terminals ADD COLUMN opened_by text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE terminals DROP COLUMN opened_by;
