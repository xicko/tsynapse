-- +goose Up
ALTER TABLE agent_approvals ADD COLUMN dangers text[] NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE agent_approvals DROP COLUMN dangers;
