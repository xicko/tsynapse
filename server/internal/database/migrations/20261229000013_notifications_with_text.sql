-- +goose Up
ALTER TABLE notification_rules
    ADD COLUMN with_text text NOT NULL DEFAULT '',
    ADD CONSTRAINT notification_rules_with_text_check CHECK (kind <> 'text' OR with_text = '');
DROP INDEX notification_rules_unique_idx;
CREATE UNIQUE INDEX notification_rules_unique_idx
    ON notification_rules (kind, lower(pattern), channel_id, lower(with_text), device_id) NULLS NOT DISTINCT;

ALTER TABLE notification_kept_kinds
    ADD COLUMN with_text text NOT NULL DEFAULT '',
    DROP CONSTRAINT notification_kept_kinds_pkey,
    ADD PRIMARY KEY (platform, app_id, channel_id, with_text);

-- +goose Down
DELETE FROM notification_kept_kinds WHERE with_text <> '';
ALTER TABLE notification_kept_kinds
    DROP COLUMN with_text,
    ADD PRIMARY KEY (platform, app_id, channel_id);

DELETE FROM notification_rules WHERE with_text <> '';
DROP INDEX notification_rules_unique_idx;
ALTER TABLE notification_rules DROP COLUMN with_text;
CREATE UNIQUE INDEX notification_rules_unique_idx
    ON notification_rules (kind, lower(pattern), channel_id, device_id) NULLS NOT DISTINCT;
