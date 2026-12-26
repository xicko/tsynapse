-- +goose Up
CREATE TABLE agent_todos (
    id uuid PRIMARY KEY,
    session_id uuid NOT NULL REFERENCES agent_sessions (id) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('question', 'try', 'do')),
    body text NOT NULL,
    choices text[] NOT NULL DEFAULT '{}',
    goes_on boolean NOT NULL DEFAULT false,
    sequence bigint NOT NULL,
    created_at timestamptz NOT NULL,
    later_until timestamptz,
    status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'answered', 'done')),
    answer text NOT NULL DEFAULT '',
    message_id uuid,
    revision bigint NOT NULL DEFAULT 1,
    settled_at timestamptz
);

CREATE INDEX agent_todos_session_idx ON agent_todos (session_id, status);
CREATE UNIQUE INDEX agent_todos_message_idx ON agent_todos (message_id) WHERE message_id IS NOT NULL;

-- +goose Down
DROP TABLE agent_todos;
