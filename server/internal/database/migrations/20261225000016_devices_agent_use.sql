-- +goose Up
ALTER TABLE device_configs ADD COLUMN agent_use text NOT NULL DEFAULT 'ask' CHECK (agent_use IN ('ask', 'allow', 'never'));

-- +goose Down
ALTER TABLE device_configs DROP COLUMN agent_use;
