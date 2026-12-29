-- +goose Up
ALTER TABLE agent_sessions ADD COLUMN stopped_loops jsonb;

-- +goose Down
ALTER TABLE agent_sessions DROP COLUMN stopped_loops;
