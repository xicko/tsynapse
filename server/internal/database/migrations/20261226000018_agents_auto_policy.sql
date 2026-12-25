-- +goose Up
ALTER TABLE agent_sessions
    DROP CONSTRAINT agent_sessions_approval_policy_check,
    ADD CONSTRAINT agent_sessions_approval_policy_check CHECK (approval_policy IN ('ask', 'read_only', 'edit', 'auto')),
    ADD COLUMN running_policy text NOT NULL DEFAULT '',
    ADD COLUMN without_auto text NOT NULL DEFAULT '';

-- +goose Down
UPDATE agent_sessions SET approval_policy = 'ask' WHERE approval_policy = 'auto';
UPDATE agent_sessions SET begun_policy = 'ask' WHERE begun_policy = 'auto';

ALTER TABLE agent_sessions
    DROP COLUMN without_auto,
    DROP COLUMN running_policy,
    DROP CONSTRAINT agent_sessions_approval_policy_check,
    ADD CONSTRAINT agent_sessions_approval_policy_check CHECK (approval_policy IN ('ask', 'read_only', 'edit'));
