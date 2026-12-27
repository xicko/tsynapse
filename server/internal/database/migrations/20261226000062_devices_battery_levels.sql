-- +goose Up
CREATE TABLE device_battery_levels (
    device_id text NOT NULL REFERENCES devices (id) ON DELETE CASCADE,
    minute timestamptz NOT NULL,
    level integer NOT NULL,
    charging boolean NOT NULL,
    holding boolean NOT NULL,
    PRIMARY KEY (device_id, minute)
);

-- +goose Down
DROP TABLE device_battery_levels;
