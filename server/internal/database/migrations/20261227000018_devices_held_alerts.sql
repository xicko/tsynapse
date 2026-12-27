-- +goose Up
CREATE TABLE device_held_alerts (
    device_id text PRIMARY KEY REFERENCES devices (id) ON DELETE CASCADE,
    held_at timestamptz NOT NULL,
    expected_on boolean NOT NULL,
    place_out_at timestamptz
);

-- +goose Down
DROP TABLE device_held_alerts;
