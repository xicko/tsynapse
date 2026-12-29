-- +goose Up
CREATE TABLE device_phone_states (
    device_id text PRIMARY KEY REFERENCES devices (id) ON DELETE CASCADE,
    free_bytes bigint NOT NULL,
    total_bytes bigint NOT NULL,
    started_at timestamptz NOT NULL,
    measured_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE device_phone_states;
