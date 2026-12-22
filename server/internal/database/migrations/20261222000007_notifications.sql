-- +goose Up
CREATE TABLE notifications (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    device_id text NOT NULL,
    platform text NOT NULL CHECK (platform IN ('android', 'windows', 'macos', 'linux')),
    app_id text NOT NULL,
    app_name text NOT NULL DEFAULT '',
    title text NOT NULL DEFAULT '',
    body text NOT NULL DEFAULT '',
    conversation text NOT NULL DEFAULT '',
    fingerprint bytea NOT NULL,
    posted_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX notifications_device_idx ON notifications (device_id, id DESC);
CREATE INDEX notifications_fingerprint_idx ON notifications (fingerprint, created_at DESC);
CREATE INDEX notifications_created_idx ON notifications (created_at);

CREATE TABLE notification_rules (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    kind text NOT NULL CHECK (kind IN ('app', 'text')),
    pattern text NOT NULL CHECK (char_length(pattern) BETWEEN 1 AND 200),
    device_id text,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE NULLS NOT DISTINCT (kind, pattern, device_id)
);

CREATE TABLE app_icons (
    app_id text PRIMARY KEY,
    icon_url text,
    checked_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE app_icons;
DROP TABLE notification_rules;
DROP TABLE notifications;
