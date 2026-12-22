-- +goose Up
CREATE TABLE audit_entries (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    at timestamptz NOT NULL DEFAULT now(),
    actor_login text NOT NULL,
    actor_device_id text NOT NULL,
    action text NOT NULL,
    target text NOT NULL,
    outcome text NOT NULL CHECK (outcome IN ('succeeded', 'failed', 'refused'))
);

-- +goose Down
DROP TABLE audit_entries;
