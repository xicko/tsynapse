-- +goose Up
ALTER TABLE agent_sessions
    ADD COLUMN agent_idle boolean NOT NULL DEFAULT false;

UPDATE agent_sessions SET agent_idle = true WHERE state = 'idle';

-- +goose Down
ALTER TABLE agent_sessions DROP COLUMN agent_idle;
