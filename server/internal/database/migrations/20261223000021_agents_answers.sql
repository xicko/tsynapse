-- +goose Up
ALTER TABLE agent_approvals
    ADD COLUMN expires_at timestamptz,
    ADD COLUMN reminded integer NOT NULL DEFAULT 0;

UPDATE agent_approvals SET expires_at = created_at + interval '10 minutes';

ALTER TABLE agent_approvals ALTER COLUMN expires_at SET NOT NULL;

ALTER TABLE agent_sessions ADD COLUMN unanswered text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE agent_sessions DROP COLUMN unanswered;

ALTER TABLE agent_approvals
    DROP COLUMN reminded,
    DROP COLUMN expires_at;
