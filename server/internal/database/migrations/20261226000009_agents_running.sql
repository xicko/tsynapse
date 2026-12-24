-- +goose Up
ALTER TABLE agent_sessions
    ADD COLUMN running_model text NOT NULL DEFAULT '',
    ADD COLUMN running_effort text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE agent_sessions
    DROP COLUMN running_effort,
    DROP COLUMN running_model;
