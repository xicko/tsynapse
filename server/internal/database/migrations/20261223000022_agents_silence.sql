-- +goose Up
ALTER TABLE agent_sessions
    ADD COLUMN last_tool text NOT NULL DEFAULT '',
    ADD COLUMN quiet_since timestamptz,
    ADD COLUMN told_quiet boolean NOT NULL DEFAULT false,
    ADD COLUMN told_away boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE agent_sessions
    DROP COLUMN told_away,
    DROP COLUMN told_quiet,
    DROP COLUMN quiet_since,
    DROP COLUMN last_tool;
