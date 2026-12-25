-- +goose Up
CREATE TABLE agent_helpers (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    session_id uuid NOT NULL REFERENCES agent_sessions (id) ON DELETE CASCADE,
    parent_id uuid,
    key text NOT NULL,
    description text NOT NULL,
    kind text NOT NULL,
    task text NOT NULL,
    state text NOT NULL CHECK (state IN ('working', 'finished', 'failed', 'stopped')),
    reason text NOT NULL DEFAULT '',
    steps bigint NOT NULL DEFAULT 0,
    newest_action text NOT NULL DEFAULT '',
    newest_tool text NOT NULL DEFAULT '',
    newest_about text NOT NULL DEFAULT '',
    last_sequence bigint NOT NULL DEFAULT 0,
    removed_through bigint NOT NULL DEFAULT 0,
    size bigint NOT NULL DEFAULT 0,
    revision bigint NOT NULL,
    started_at timestamptz NOT NULL,
    ended_at timestamptz,
    UNIQUE (session_id, key)
);

CREATE INDEX agent_helpers_revision_idx ON agent_helpers (session_id, revision);
CREATE INDEX agent_helpers_working_idx ON agent_helpers (session_id) WHERE state = 'working';

CREATE TABLE agent_helper_events (
    helper_id uuid NOT NULL REFERENCES agent_helpers (id) ON DELETE CASCADE,
    sequence bigint NOT NULL,
    kind text NOT NULL CHECK (kind IN ('prompt', 'message', 'tool', 'result')),
    body text NOT NULL DEFAULT '',
    tool text NOT NULL DEFAULT '',
    detail text NOT NULL DEFAULT '',
    at timestamptz NOT NULL,
    call text NOT NULL DEFAULT '',
    action text NOT NULL DEFAULT '',
    about text NOT NULL DEFAULT '',
    changes jsonb,
    starts uuid,
    PRIMARY KEY (helper_id, sequence)
);

ALTER TABLE agent_events ADD COLUMN starts uuid;

ALTER TABLE agent_sessions
    ADD COLUMN helpers bigint NOT NULL DEFAULT 0,
    ADD COLUMN helpers_revision bigint NOT NULL DEFAULT 0;

ALTER TABLE agent_approvals ADD COLUMN helper jsonb;

-- +goose Down
ALTER TABLE agent_approvals DROP COLUMN helper;
ALTER TABLE agent_sessions
    DROP COLUMN helpers_revision,
    DROP COLUMN helpers;
ALTER TABLE agent_events DROP COLUMN starts;
DROP TABLE agent_helper_events;
DROP TABLE agent_helpers;
