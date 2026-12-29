-- +goose Up
ALTER TABLE agent_sessions ADD COLUMN opinion_changes boolean NOT NULL DEFAULT false;

-- +goose Down
DELETE FROM agent_sessions WHERE opinion_changes;
ALTER TABLE agent_sessions DROP COLUMN opinion_changes;
