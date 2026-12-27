-- +goose Up
ALTER TABLE problems ADD COLUMN texts jsonb NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE problems DROP COLUMN texts;
