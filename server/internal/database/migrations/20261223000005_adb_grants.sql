-- +goose Up
CREATE TABLE device_adb_grants (
    device_id text NOT NULL REFERENCES devices (id) ON DELETE CASCADE,
    node_id text NOT NULL REFERENCES devices (id) ON DELETE CASCADE,
    allowed_at timestamptz NOT NULL,
    PRIMARY KEY (device_id, node_id)
);

-- +goose Down
DROP TABLE device_adb_grants;
