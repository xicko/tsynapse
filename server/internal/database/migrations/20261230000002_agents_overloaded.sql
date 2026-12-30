-- +goose Up
ALTER TABLE agent_sessions
    ADD COLUMN is_overloaded boolean NOT NULL DEFAULT false,
    ADD COLUMN overloaded_model text NOT NULL DEFAULT '',
    ADD COLUMN switched_from text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE agent_sessions
    DROP COLUMN switched_from,
    DROP COLUMN overloaded_model,
    DROP COLUMN is_overloaded;
