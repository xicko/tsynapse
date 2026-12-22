-- +goose Up
CREATE TABLE devices (
    id text PRIMARY KEY,
    name text NOT NULL,
    hostname text NOT NULL,
    os text NOT NULL,
    owner_login text NOT NULL DEFAULT '',
    addresses inet[] NOT NULL,
    tags text[] NOT NULL DEFAULT '{}',
    online boolean NOT NULL,
    last_seen_at timestamptz,
    key_expires_at timestamptz,
    first_synced_at timestamptz NOT NULL DEFAULT now(),
    synced_at timestamptz NOT NULL DEFAULT now(),
    removed_at timestamptz
);

CREATE TABLE device_configs (
    device_id text PRIMARY KEY REFERENCES devices (id) ON DELETE CASCADE,
    battery_sync_enabled boolean NOT NULL DEFAULT true,
    alerts_enabled boolean NOT NULL DEFAULT true,
    mac_address macaddr,
    adb_port integer CHECK (adb_port BETWEEN 1 AND 65535),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE device_batteries (
    device_id text PRIMARY KEY REFERENCES devices (id) ON DELETE CASCADE,
    level integer NOT NULL CHECK (level BETWEEN 0 AND 100),
    charging boolean NOT NULL,
    measured_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE device_batteries;
DROP TABLE device_configs;
DROP TABLE devices;
