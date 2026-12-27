-- +goose Up
CREATE TABLE notification_answers (
    key text PRIMARY KEY CHECK (char_length(key) BETWEEN 8 AND 64),
    notification_id uuid NOT NULL,
    device_id text NOT NULL,
    outcome text NOT NULL DEFAULT 'unknown' CHECK (outcome IN ('done', 'gone', 'changed', 'off', 'failed', 'unknown')),
    handed_over_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE notification_answers;
