-- +goose Up
ALTER TABLE agent_messages
    ADD COLUMN after_turn boolean NOT NULL DEFAULT false,
    ADD COLUMN revision bigint NOT NULL DEFAULT 1,
    ADD COLUMN edited_until timestamptz;

ALTER TABLE agent_sessions ADD COLUMN queue_held text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE agent_sessions DROP COLUMN queue_held;

ALTER TABLE agent_messages
    DROP COLUMN edited_until,
    DROP COLUMN revision,
    DROP COLUMN after_turn;
