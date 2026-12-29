-- +goose Up
ALTER TABLE agent_sessions
    ADD COLUMN was_worker boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE agent_sessions
    DROP COLUMN was_worker;
