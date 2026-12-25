-- +goose Up
ALTER TABLE agent_events DROP CONSTRAINT agent_events_kind_check;
ALTER TABLE agent_events
    ADD CONSTRAINT agent_events_kind_check CHECK (kind IN ('prompt', 'message', 'tool', 'result', 'state', 'error', 'page'));

CREATE TABLE agent_pages (
    id uuid PRIMARY KEY REFERENCES agent_attachments (id) ON DELETE CASCADE,
    session_id uuid NOT NULL REFERENCES agent_sessions (id) ON DELETE CASCADE,
    title text NOT NULL,
    address text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL
);

CREATE INDEX agent_pages_session_idx ON agent_pages (session_id);
CREATE UNIQUE INDEX agent_pages_address_idx ON agent_pages (session_id, address) WHERE address <> '';

-- +goose Down
DROP TABLE agent_pages;

DELETE FROM agent_events WHERE kind = 'page';
ALTER TABLE agent_events DROP CONSTRAINT agent_events_kind_check;
ALTER TABLE agent_events
    ADD CONSTRAINT agent_events_kind_check CHECK (kind IN ('prompt', 'message', 'tool', 'result', 'state', 'error'));
