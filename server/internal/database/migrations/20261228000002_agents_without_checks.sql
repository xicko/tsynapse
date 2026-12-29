-- +goose Up
ALTER TABLE agent_sessions
    ADD COLUMN without_checks_since timestamptz,
    ADD COLUMN checks_event bigint NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE agent_sessions
    DROP COLUMN without_checks_since,
    DROP COLUMN checks_event;
