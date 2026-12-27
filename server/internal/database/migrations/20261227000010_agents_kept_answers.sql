-- +goose Up
ALTER TABLE agent_approvals ADD COLUMN kept_answer jsonb;

-- +goose Down
ALTER TABLE agent_approvals DROP COLUMN kept_answer;
