-- +goose Up
ALTER TABLE agent_sessions
    ADD COLUMN request_key text,
    ADD COLUMN position integer NOT NULL DEFAULT 0;

CREATE UNIQUE INDEX agent_sessions_request_idx ON agent_sessions (created_by, request_key, position) WHERE request_key IS NOT NULL;

CREATE TABLE agent_messages (
    id uuid PRIMARY KEY,
    session_id uuid NOT NULL REFERENCES agent_sessions (id) ON DELETE CASCADE,
    request_key text NOT NULL,
    body text NOT NULL,
    digest bytea NOT NULL,
    status text NOT NULL DEFAULT 'waiting' CHECK (status IN ('waiting', 'delivered', 'dropped')),
    created_by text NOT NULL,
    login text NOT NULL,
    tags text[] NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL
);

CREATE UNIQUE INDEX agent_messages_request_idx ON agent_messages (created_by, request_key);

CREATE INDEX agent_messages_waiting_idx ON agent_messages (session_id, id) WHERE status = 'waiting';

-- +goose Down
DROP TABLE agent_messages;

DROP INDEX agent_sessions_request_idx;

ALTER TABLE agent_sessions
    DROP COLUMN position,
    DROP COLUMN request_key;
