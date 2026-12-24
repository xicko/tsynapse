-- +goose Up
ALTER TABLE agent_approvals
    ADD COLUMN kind text NOT NULL DEFAULT 'permission' CHECK (kind IN ('permission', 'question', 'plan')),
    ADD COLUMN questions jsonb,
    ADD COLUMN answers jsonb;
ALTER TABLE agent_sessions
    ADD COLUMN plan text NOT NULL DEFAULT '' CHECK (plan IN ('', 'wanted', 'approved'));
ALTER TABLE agent_events
    ADD COLUMN asked jsonb;

-- +goose Down
ALTER TABLE agent_events
    DROP COLUMN asked;
ALTER TABLE agent_sessions
    DROP COLUMN plan;
ALTER TABLE agent_approvals
    DROP COLUMN answers,
    DROP COLUMN questions,
    DROP COLUMN kind;
