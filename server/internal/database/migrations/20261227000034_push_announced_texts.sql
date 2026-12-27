-- +goose Up
ALTER TABLE push_announced ADD COLUMN texts jsonb NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE push_announced DROP COLUMN texts;
