-- +goose Up
ALTER TABLE agent_sessions
    ADD COLUMN background bigint NOT NULL DEFAULT 0 CHECK (background >= 0);

-- +goose Down
ALTER TABLE agent_sessions
    DROP COLUMN background;
