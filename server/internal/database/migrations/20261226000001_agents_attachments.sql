-- +goose Up
CREATE TABLE agent_attachments (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    media_type text NOT NULL,
    size_bytes bigint NOT NULL,
    sha256 bytea NOT NULL,
    created_by text NOT NULL,
    created_at timestamptz NOT NULL
);

CREATE INDEX agent_attachments_created_idx ON agent_attachments (created_at);

CREATE TABLE agent_session_attachments (
    session_id uuid NOT NULL REFERENCES agent_sessions (id) ON DELETE CASCADE,
    attachment_id uuid NOT NULL REFERENCES agent_attachments (id),
    created_at timestamptz NOT NULL,
    PRIMARY KEY (session_id, attachment_id)
);

CREATE INDEX agent_session_attachments_attachment_idx ON agent_session_attachments (attachment_id);

ALTER TABLE agent_sessions ADD COLUMN attachments uuid[] NOT NULL DEFAULT '{}';
ALTER TABLE agent_messages ADD COLUMN attachments uuid[] NOT NULL DEFAULT '{}';
ALTER TABLE agent_events ADD COLUMN attachments uuid[] NOT NULL DEFAULT '{}';

CREATE INDEX agent_events_attachments_idx ON agent_events (session_id) WHERE attachments <> '{}';

-- +goose Down
DROP INDEX agent_events_attachments_idx;

ALTER TABLE agent_events DROP COLUMN attachments;
ALTER TABLE agent_messages DROP COLUMN attachments;
ALTER TABLE agent_sessions DROP COLUMN attachments;

DROP TABLE agent_session_attachments;
DROP TABLE agent_attachments;
