-- +goose Up
CREATE EXTENSION IF NOT EXISTS pg_trgm;

ALTER TABLE notifications ADD COLUMN search_text text NOT NULL GENERATED ALWAYS AS (
    lower(normalize(app_id || E'\n' || app_name || E'\n' || title || E'\n' || body || E'\n' || conversation, NFC))
) STORED;

CREATE INDEX notifications_search_idx ON notifications USING gin (search_text gin_trgm_ops);
CREATE INDEX notifications_app_idx ON notifications (lower(app_id), id DESC);
CREATE INDEX notifications_posted_idx ON notifications (posted_at);

ALTER TABLE notification_rules DROP CONSTRAINT notification_rules_kind_pattern_device_id_key;
CREATE UNIQUE INDEX notification_rules_unique_idx
    ON notification_rules (kind, lower(pattern), device_id) NULLS NOT DISTINCT;

ALTER TABLE app_icons
    ADD COLUMN app_name text NOT NULL DEFAULT '',
    ADD COLUMN recheck_at timestamptz NOT NULL DEFAULT now(),
    DROP COLUMN checked_at;

-- +goose Down
ALTER TABLE app_icons
    ADD COLUMN checked_at timestamptz NOT NULL DEFAULT now(),
    DROP COLUMN recheck_at,
    DROP COLUMN app_name;

DROP INDEX notification_rules_unique_idx;
ALTER TABLE notification_rules
    ADD CONSTRAINT notification_rules_kind_pattern_device_id_key UNIQUE NULLS NOT DISTINCT (kind, pattern, device_id);

DROP INDEX notifications_posted_idx;
DROP INDEX notifications_app_idx;
DROP INDEX notifications_search_idx;
ALTER TABLE notifications DROP COLUMN search_text;
