-- +goose Up
CREATE TABLE notification_limited_rules (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    kind text NOT NULL CHECK (kind IN ('app', 'text', 'channel')),
    pattern text NOT NULL CHECK (char_length(pattern) BETWEEN 1 AND 200),
    channel_id text NOT NULL DEFAULT '',
    channel_name text NOT NULL DEFAULT '',
    device_id text,
    created_at timestamptz NOT NULL DEFAULT now(),
    only_collects boolean NOT NULL,
    with_text text NOT NULL,
    CHECK ((kind = 'channel') = (channel_id <> '')),
    CHECK (kind <> 'text' OR with_text = ''),
    CHECK (only_collects OR with_text <> '')
);
CREATE UNIQUE INDEX notification_limited_rules_unique_idx
    ON notification_limited_rules (kind, lower(pattern), channel_id, lower(with_text), device_id) NULLS NOT DISTINCT;

INSERT INTO notification_limited_rules (id, kind, pattern, channel_id, channel_name, device_id, created_at, only_collects, with_text)
SELECT id, kind, pattern, channel_id, channel_name, device_id, created_at, only_collects, with_text FROM notification_rules
WHERE only_collects OR with_text <> '';
DELETE FROM notification_rules WHERE only_collects OR with_text <> '';

CREATE VIEW every_notification_rule AS
SELECT id, kind, pattern, channel_id, channel_name, device_id, created_at, false AS only_collects, ''::text AS with_text
FROM notification_rules
UNION ALL
SELECT id, kind, pattern, channel_id, channel_name, device_id, created_at, only_collects, with_text
FROM notification_limited_rules;

-- +goose Down
DROP VIEW every_notification_rule;
INSERT INTO notification_rules (id, kind, pattern, channel_id, channel_name, device_id, created_at, only_collects, with_text)
SELECT id, kind, pattern, channel_id, channel_name, device_id, created_at, only_collects, with_text FROM notification_limited_rules
ON CONFLICT DO NOTHING;
DROP TABLE notification_limited_rules;
