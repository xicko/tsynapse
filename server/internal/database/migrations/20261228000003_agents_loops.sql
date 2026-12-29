-- +goose Up
ALTER TABLE agent_sessions ADD COLUMN loops jsonb;

-- +goose Down
ALTER TABLE agent_sessions DROP COLUMN loops;
