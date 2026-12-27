-- +goose Up
ALTER TABLE agent_sessions ADD COLUMN conversation_from text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE agent_sessions DROP COLUMN conversation_from;
