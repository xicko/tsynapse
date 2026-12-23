-- +goose Up
CREATE TABLE device_facts (
    device_id text PRIMARY KEY,
    kind text NOT NULL CHECK (kind IN ('phone', 'tablet', 'laptop', 'desktop', 'server', 'unknown')),
    model text NOT NULL,
    system text NOT NULL,
    chosen_name text NOT NULL,
    app_version text NOT NULL,
    reported_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE device_facts;
