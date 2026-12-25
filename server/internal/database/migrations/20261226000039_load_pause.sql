-- +goose Up
ALTER TABLE agent_limits
    ADD COLUMN paused_at      timestamptz,
    ADD COLUMN former_percent integer CHECK (former_percent BETWEEN 0 AND 100);

-- +goose Down
ALTER TABLE agent_limits
    DROP COLUMN paused_at,
    DROP COLUMN former_percent;
