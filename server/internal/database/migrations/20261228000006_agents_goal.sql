-- +goose Up
ALTER TABLE agent_sessions ADD COLUMN goal jsonb;

-- +goose Down
ALTER TABLE agent_sessions DROP COLUMN goal;
