-- +goose Up
ALTER TABLE agent_sessions
    ADD COLUMN kept boolean NOT NULL DEFAULT false,
    ADD COLUMN removed_through bigint NOT NULL DEFAULT 0;

CREATE INDEX agent_sessions_updated_idx ON agent_sessions (updated_at DESC, id DESC);

-- +goose Down
DROP INDEX agent_sessions_updated_idx;

ALTER TABLE agent_sessions
    DROP COLUMN removed_through,
    DROP COLUMN kept;
