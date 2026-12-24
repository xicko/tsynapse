-- +goose Up
CREATE FUNCTION notification_source_id(device_id text, platform text, app_id text, app_name text) RETURNS bigint
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
    RETURN ('x' || left(md5(device_id || E'\n' || platform || E'\n' || app_id || E'\n' || app_name), 16))::bit(64)::bigint;

CREATE TABLE notification_sources (
    id bigint PRIMARY KEY,
    device_id text NOT NULL,
    platform text NOT NULL CHECK (platform IN ('android', 'windows', 'macos', 'linux')),
    app_id text NOT NULL,
    app_name text NOT NULL
);

INSERT INTO notification_sources (id, device_id, platform, app_id, app_name)
SELECT DISTINCT notification_source_id(device_id, platform, app_id, app_name), device_id, platform, app_id, app_name
FROM notifications;

CREATE TABLE compact_notifications (
    id uuid NOT NULL DEFAULT uuidv7(),
    posted_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    source_id bigint NOT NULL,
    dismissed_at timestamptz,
    silent boolean NOT NULL DEFAULT false,
    title text NOT NULL DEFAULT '',
    body text NOT NULL DEFAULT '',
    conversation text NOT NULL DEFAULT '',
    shown_as text NOT NULL DEFAULT ''
) WITH (autovacuum_vacuum_scale_factor = 0.05);

INSERT INTO compact_notifications (
    id, posted_at, created_at, source_id, dismissed_at, silent, title, body, conversation, shown_as
)
SELECT id, posted_at, created_at, notification_source_id(device_id, platform, app_id, app_name), dismissed_at, silent,
    normalize(title, NFC), normalize(body, NFC), normalize(conversation, NFC), shown_as
FROM notifications
ORDER BY id;

DROP TABLE notifications;
ALTER TABLE compact_notifications RENAME TO notifications;
ALTER TABLE notifications ADD CONSTRAINT notifications_pkey PRIMARY KEY (id);
ALTER TABLE notifications ADD CONSTRAINT notifications_source_id_fkey
    FOREIGN KEY (source_id) REFERENCES notification_sources (id);
CREATE INDEX notifications_source_idx ON notifications (source_id);
CREATE INDEX notifications_shown_as_idx ON notifications USING hash (shown_as) WHERE shown_as <> '';
CREATE INDEX notifications_posted_idx ON notifications USING brin (posted_at) WITH (pages_per_range = 16);

DROP EXTENSION IF EXISTS pg_trgm;

-- +goose Down
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE wide_notifications (
    id uuid NOT NULL DEFAULT uuidv7(),
    device_id text NOT NULL,
    platform text NOT NULL CHECK (platform IN ('android', 'windows', 'macos', 'linux')),
    app_id text NOT NULL,
    app_name text NOT NULL DEFAULT '',
    title text NOT NULL DEFAULT '',
    body text NOT NULL DEFAULT '',
    conversation text NOT NULL DEFAULT '',
    posted_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    search_text text NOT NULL GENERATED ALWAYS AS (
        lower(normalize(app_id || E'\n' || app_name || E'\n' || title || E'\n' || body || E'\n' || conversation, NFC))
    ) STORED,
    shown_as text NOT NULL DEFAULT '',
    silent boolean NOT NULL DEFAULT false,
    dismissed_at timestamptz
);

INSERT INTO wide_notifications (
    id, device_id, platform, app_id, app_name, title, body, conversation, posted_at, created_at, shown_as, silent, dismissed_at
)
SELECT notifications.id, device_id, platform, app_id, app_name, title, body, conversation, posted_at, created_at, shown_as,
    silent, dismissed_at
FROM notifications
JOIN notification_sources ON notification_sources.id = notifications.source_id
ORDER BY notifications.id;

DROP TABLE notifications;
DROP TABLE notification_sources;
DROP FUNCTION notification_source_id;
ALTER TABLE wide_notifications RENAME TO notifications;
ALTER TABLE notifications RENAME CONSTRAINT wide_notifications_platform_check TO notifications_platform_check;
ALTER TABLE notifications ADD CONSTRAINT notifications_pkey PRIMARY KEY (id);
CREATE INDEX notifications_device_idx ON notifications (device_id, id DESC);
CREATE INDEX notifications_created_idx ON notifications (created_at);
CREATE INDEX notifications_search_idx ON notifications USING gin (search_text gin_trgm_ops);
CREATE INDEX notifications_app_idx ON notifications (lower(app_id), id DESC);
CREATE INDEX notifications_posted_idx ON notifications (posted_at);
CREATE INDEX notifications_shown_as_idx ON notifications (device_id, shown_as, id)
    WHERE shown_as <> '' AND dismissed_at IS NULL;
