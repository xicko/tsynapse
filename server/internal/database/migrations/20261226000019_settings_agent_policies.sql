-- +goose Up
ALTER TABLE settings
    ADD COLUMN agent_policies jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(agent_policies) = 'object'),
    ADD COLUMN agent_policy_exceptions jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(agent_policy_exceptions) = 'object');

-- +goose Down
ALTER TABLE settings
    DROP COLUMN agent_policy_exceptions,
    DROP COLUMN agent_policies;
