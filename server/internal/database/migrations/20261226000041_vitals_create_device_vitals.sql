-- +goose Up
CREATE TABLE device_vitals (
    device_id text NOT NULL REFERENCES devices (id) ON DELETE CASCADE,
    minute timestamptz NOT NULL,
    processor real,
    memory real,
    temperature real,
    received_per_second bigint,
    sent_per_second bigint,
    PRIMARY KEY (device_id, minute)
);

-- +goose Down
DROP TABLE device_vitals;
