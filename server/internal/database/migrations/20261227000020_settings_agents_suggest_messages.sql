-- +goose Up
ALTER TABLE settings ADD COLUMN agents_suggest_messages boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE settings DROP COLUMN agents_suggest_messages;
