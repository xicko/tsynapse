-- +goose Up
CREATE TABLE consents (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    login text NOT NULL,
    device_id text NOT NULL,
    device_name text NOT NULL,
    digest bytea NOT NULL,
    says jsonb NOT NULL,
    detail text NOT NULL,
    created_at timestamptz NOT NULL,
    pushed_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    allowed boolean,
    decided_by text NOT NULL DEFAULT '',
    used_at timestamptz
);
CREATE INDEX consents_of_a_device ON consents (device_id, created_at);

-- +goose Down
DROP TABLE consents;
