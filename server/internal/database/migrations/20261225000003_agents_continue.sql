-- +goose Up
ALTER TABLE agent_sessions
    ADD COLUMN continues text NOT NULL DEFAULT '' CHECK (continues IN ('', 'restart', 'limit')),
    ADD COLUMN continue_at timestamptz,
    ADD COLUMN continue_told boolean NOT NULL DEFAULT false;

CREATE INDEX agent_sessions_continues_idx ON agent_sessions (id) WHERE continues <> '';

CREATE TABLE agent_continuations (
    session_id uuid NOT NULL REFERENCES agent_sessions (id) ON DELETE CASCADE,
    reason text NOT NULL CHECK (reason IN ('restart', 'limit')),
    at timestamptz NOT NULL
);

CREATE INDEX agent_continuations_session_idx ON agent_continuations (session_id, at);

-- +goose Down
DROP TABLE agent_continuations;

DROP INDEX agent_sessions_continues_idx;

ALTER TABLE agent_sessions
    DROP COLUMN continue_told,
    DROP COLUMN continue_at,
    DROP COLUMN continues;
