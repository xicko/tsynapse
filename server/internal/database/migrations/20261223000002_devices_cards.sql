-- +goose Up
CREATE TABLE device_cards (
    device_id text NOT NULL REFERENCES devices (id) ON DELETE CASCADE,
    mac_address macaddr NOT NULL,
    source text NOT NULL CHECK (source IN ('computer', 'neighbour')),
    name text NOT NULL DEFAULT '',
    medium text NOT NULL CHECK (medium IN ('wired', 'wireless', 'unknown')),
    network cidr NOT NULL,
    address inet NOT NULL,
    router_mac_address macaddr,
    last_seen_at timestamptz NOT NULL,
    PRIMARY KEY (device_id, mac_address)
);

-- +goose Down
DROP TABLE device_cards;
