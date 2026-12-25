-- +goose Up
CREATE TABLE agent_unknown_messages (
    node_id text NOT NULL,
    provider text NOT NULL,
    kind text NOT NULL,
    version text NOT NULL DEFAULT '',
    count bigint NOT NULL CHECK (count > 0),
    first_at timestamptz NOT NULL,
    last_at timestamptz NOT NULL,
    PRIMARY KEY (node_id, provider, kind)
);

-- +goose Down
DROP TABLE agent_unknown_messages;
