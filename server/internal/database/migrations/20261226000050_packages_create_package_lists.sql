-- +goose Up
CREATE TABLE package_lists (
    node_id text        PRIMARY KEY REFERENCES nodes (id) ON DELETE CASCADE,
    lists   jsonb       NOT NULL CHECK (jsonb_typeof(lists) = 'array'),
    read_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE package_lists;
