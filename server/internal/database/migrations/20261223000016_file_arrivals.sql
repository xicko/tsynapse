-- +goose Up
CREATE TABLE file_arrivals (
    id uuid PRIMARY KEY,
    recipient_id text NOT NULL,
    sender_id text NOT NULL,
    transfer_key text NOT NULL,
    name text NOT NULL,
    size_bytes bigint NOT NULL CHECK (size_bytes >= 0),
    way text NOT NULL CHECK (way IN ('direct', 'hub')),
    arrived_at timestamptz NOT NULL,
    UNIQUE (recipient_id, sender_id, transfer_key)
);

CREATE INDEX file_arrivals_arrived_at ON file_arrivals (arrived_at);

-- +goose Down
DROP TABLE file_arrivals;
