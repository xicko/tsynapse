-- +goose Up
CREATE TABLE device_wake_readiness (
    device_id text PRIMARY KEY REFERENCES devices (id) ON DELETE CASCADE,
    checks jsonb NOT NULL,
    read_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE device_wake_readiness;
