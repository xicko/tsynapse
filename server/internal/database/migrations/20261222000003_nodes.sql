-- +goose Up
CREATE TABLE nodes (
    id text PRIMARY KEY,
    name text NOT NULL,
    version text NOT NULL,
    os text NOT NULL,
    arch text NOT NULL,
    capabilities text[] NOT NULL,
    connected boolean NOT NULL,
    connected_at timestamptz NOT NULL,
    disconnected_at timestamptz
);

-- +goose Down
DROP TABLE nodes;
