-- +goose Up
ALTER TABLE agent_sessions ADD COLUMN suggested_title text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE agent_sessions DROP COLUMN suggested_title;
