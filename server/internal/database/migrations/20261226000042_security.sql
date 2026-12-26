-- +goose Up
CREATE TABLE security_events (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    kind text NOT NULL,
    device_id text NOT NULL,
    device_name text NOT NULL,
    other_device_id text NOT NULL,
    other_name text NOT NULL,
    count bigint NOT NULL DEFAULT 1 CHECK (count > 0),
    first_at timestamptz NOT NULL,
    last_at timestamptz NOT NULL,
    told_at timestamptz
);

CREATE INDEX security_events_newest ON security_events (last_at DESC, id DESC);

CREATE TABLE security_choices (
    kind text PRIMARY KEY,
    choice text NOT NULL CHECK (choice IN ('off', 'list', 'message')),
    chosen_at timestamptz NOT NULL
);

INSERT INTO security_choices (kind, choice, chosen_at)
SELECT 'new-device', 'list', now() FROM settings WHERE NOT alerts_enabled;

-- +goose Down
DROP TABLE security_choices;
DROP TABLE security_events;
