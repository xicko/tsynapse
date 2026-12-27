-- +goose Up
ALTER TABLE agent_sessions ADD COLUMN suggested_message text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE agent_sessions DROP COLUMN suggested_message;
