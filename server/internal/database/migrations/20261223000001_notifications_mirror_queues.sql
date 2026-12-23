-- +goose Up
CREATE TABLE mirror_queues (
    device_id text NOT NULL,
    queue_id uuid NOT NULL,
    last_sequence bigint NOT NULL DEFAULT 0,
    waiting bigint NOT NULL DEFAULT 0,
    last_received_at timestamptz NOT NULL,
    PRIMARY KEY (device_id, queue_id)
);

CREATE INDEX mirror_queues_received_idx ON mirror_queues (last_received_at);

-- +goose Down
DROP TABLE mirror_queues;
