-- +goose Up
ALTER TABLE notification_sources
    ADD COLUMN channel_id text NOT NULL DEFAULT '',
    ADD COLUMN channel_name text NOT NULL DEFAULT '';

DROP FUNCTION notification_source_id;
CREATE FUNCTION notification_source_id(device_id text, platform text, app_id text, app_name text, channel_id text DEFAULT '')
    RETURNS bigint
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
    RETURN ('x' || left(md5(
        device_id || E'\n' || platform || E'\n' || app_id || E'\n' || app_name
            || CASE channel_id WHEN '' THEN '' ELSE E'\n' || channel_id END
    ), 16))::bit(64)::bigint;

ALTER TABLE notification_rules
    ADD COLUMN channel_id text NOT NULL DEFAULT '',
    ADD COLUMN channel_name text NOT NULL DEFAULT '',
    DROP CONSTRAINT notification_rules_kind_check,
    ADD CONSTRAINT notification_rules_kind_check CHECK (kind IN ('app', 'text', 'channel')),
    ADD CONSTRAINT notification_rules_channel_check CHECK ((kind = 'channel') = (channel_id <> ''));
DROP INDEX notification_rules_unique_idx;
CREATE UNIQUE INDEX notification_rules_unique_idx
    ON notification_rules (kind, lower(pattern), channel_id, device_id) NULLS NOT DISTINCT;

-- +goose Down
DELETE FROM notification_rules WHERE kind = 'channel';
DROP INDEX notification_rules_unique_idx;
ALTER TABLE notification_rules
    DROP CONSTRAINT notification_rules_channel_check,
    DROP CONSTRAINT notification_rules_kind_check,
    ADD CONSTRAINT notification_rules_kind_check CHECK (kind IN ('app', 'text')),
    DROP COLUMN channel_name,
    DROP COLUMN channel_id;
CREATE UNIQUE INDEX notification_rules_unique_idx
    ON notification_rules (kind, lower(pattern), device_id) NULLS NOT DISTINCT;

INSERT INTO notification_sources (id, device_id, platform, app_id, app_name)
SELECT DISTINCT notification_source_id(device_id, platform, app_id, app_name), device_id, platform, app_id, app_name
FROM notification_sources
WHERE channel_id <> ''
ON CONFLICT (id) DO NOTHING;
UPDATE notifications
SET source_id = notification_source_id(sources.device_id, sources.platform, sources.app_id, sources.app_name)
FROM notification_sources AS sources
WHERE sources.id = notifications.source_id AND sources.channel_id <> '';
DELETE FROM notification_sources WHERE channel_id <> '';
ALTER TABLE notification_sources
    DROP COLUMN channel_name,
    DROP COLUMN channel_id;

DROP FUNCTION notification_source_id;
CREATE FUNCTION notification_source_id(device_id text, platform text, app_id text, app_name text) RETURNS bigint
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
    RETURN ('x' || left(md5(device_id || E'\n' || platform || E'\n' || app_id || E'\n' || app_name), 16))::bit(64)::bigint;
