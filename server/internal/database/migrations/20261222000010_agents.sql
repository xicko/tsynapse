-- +goose Up
CREATE TABLE agent_sessions (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    group_id uuid,
    node_id text NOT NULL,
    provider text NOT NULL,
    directory text NOT NULL,
    title text NOT NULL,
    prompt text NOT NULL,
    model text NOT NULL DEFAULT '',
    approval_policy text NOT NULL CHECK (approval_policy IN ('ask', 'read_only', 'edit')),
    state text NOT NULL CHECK (state IN ('starting', 'working', 'waiting', 'idle', 'stopped', 'failed')),
    resume_token text NOT NULL DEFAULT '',
    failure text NOT NULL DEFAULT '',
    created_by text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    ended_at timestamptz
);

CREATE INDEX agent_sessions_group_idx ON agent_sessions (group_id) WHERE group_id IS NOT NULL;

CREATE TABLE agent_events (
    session_id uuid NOT NULL REFERENCES agent_sessions (id) ON DELETE CASCADE,
    sequence bigint NOT NULL,
    kind text NOT NULL CHECK (kind IN ('prompt', 'message', 'tool', 'result', 'state', 'error')),
    body text NOT NULL DEFAULT '',
    tool text NOT NULL DEFAULT '',
    detail text NOT NULL DEFAULT '',
    at timestamptz NOT NULL,
    PRIMARY KEY (session_id, sequence)
);

CREATE TABLE agent_approvals (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    session_id uuid NOT NULL REFERENCES agent_sessions (id) ON DELETE CASCADE,
    tool text NOT NULL,
    summary text NOT NULL,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'allowed', 'denied', 'expired')),
    reason text NOT NULL DEFAULT '',
    decided_by text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    decided_at timestamptz
);

CREATE INDEX agent_approvals_pending_idx ON agent_approvals (id DESC) WHERE status = 'pending';

-- +goose Down
DROP TABLE agent_approvals;
DROP TABLE agent_events;
DROP TABLE agent_sessions;
