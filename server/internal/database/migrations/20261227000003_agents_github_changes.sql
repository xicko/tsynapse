-- +goose Up
CREATE TABLE agent_github_changes (
    node_id    text        PRIMARY KEY REFERENCES nodes (id) ON DELETE CASCADE,
    allowed_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE agent_github_changes;
