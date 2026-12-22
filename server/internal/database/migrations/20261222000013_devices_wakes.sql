-- +goose Up
CREATE TABLE device_wakes (
    device_id text PRIMARY KEY REFERENCES devices (id) ON DELETE CASCADE,
    attempted_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE device_wakes;
