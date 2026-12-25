-- +goose Up
CREATE TABLE agent_tokens (
    session_id uuid NOT NULL REFERENCES agent_sessions (id) ON DELETE CASCADE,
    conversation text NOT NULL,
    at timestamptz NOT NULL,
    input bigint NOT NULL,
    cache_write bigint NOT NULL,
    cache_read bigint NOT NULL,
    output bigint NOT NULL,
    PRIMARY KEY (session_id, conversation, at)
);

CREATE INDEX agent_tokens_at_idx ON agent_tokens (at);

ALTER TABLE agent_sessions ADD COLUMN tokens_counted_at timestamptz;

-- +goose Down
ALTER TABLE agent_sessions DROP COLUMN tokens_counted_at;

DROP TABLE agent_tokens;
