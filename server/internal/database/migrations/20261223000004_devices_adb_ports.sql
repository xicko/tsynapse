-- +goose Up
CREATE TABLE device_adb_ports (
    device_id text PRIMARY KEY REFERENCES devices (id) ON DELETE CASCADE,
    port integer NOT NULL CHECK (port BETWEEN 1 AND 65535),
    source text NOT NULL CHECK (source IN ('device', 'hub')),
    wireless_debugging boolean NOT NULL DEFAULT false,
    found_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE device_adb_ports;
