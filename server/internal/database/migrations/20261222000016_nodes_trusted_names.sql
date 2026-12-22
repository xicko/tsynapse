-- +goose Up
CREATE TABLE trusted_node_names (
    name text PRIMARY KEY,
    node_id text NOT NULL,
    claimed_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE trusted_node_names;
