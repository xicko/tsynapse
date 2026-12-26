-- +goose Up
CREATE TABLE node_disk_rooms (
    node_id text NOT NULL REFERENCES nodes (id) ON DELETE CASCADE,
    name text NOT NULL,
    minute timestamptz NOT NULL,
    free_bytes bigint NOT NULL,
    PRIMARY KEY (node_id, name, minute)
);

-- +goose Down
DROP TABLE node_disk_rooms;
