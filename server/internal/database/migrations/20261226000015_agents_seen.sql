-- +goose Up
ALTER TABLE agent_sessions ADD COLUMN seen_through bigint NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE agent_sessions DROP COLUMN seen_through;
