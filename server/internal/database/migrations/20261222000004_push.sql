-- +goose Up
CREATE TABLE push_tokens (
    device_id text NOT NULL,
    provider text NOT NULL CHECK (provider IN ('fcm')),
    token text NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (device_id, provider)
);

-- +goose Down
DROP TABLE push_tokens;
