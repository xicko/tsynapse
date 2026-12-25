-- +goose Up
CREATE TABLE agent_limits (
    node_id    text        PRIMARY KEY REFERENCES nodes (id) ON DELETE CASCADE,
    percent    integer     CHECK (percent BETWEEN 0 AND 100),
    changed_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE agent_limits;
