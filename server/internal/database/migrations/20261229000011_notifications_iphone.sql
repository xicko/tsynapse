-- +goose Up
ALTER TABLE notification_sources DROP CONSTRAINT notification_sources_platform_check;
ALTER TABLE notification_sources ADD CONSTRAINT notification_sources_platform_check
    CHECK (platform IN ('android', 'windows', 'macos', 'linux', 'ios'));

-- +goose Down
DELETE FROM notifications USING notification_sources
WHERE notifications.source_id = notification_sources.id AND notification_sources.platform = 'ios';
DELETE FROM notification_sources WHERE platform = 'ios';
ALTER TABLE notification_sources DROP CONSTRAINT notification_sources_platform_check;
ALTER TABLE notification_sources ADD CONSTRAINT notification_sources_platform_check
    CHECK (platform IN ('android', 'windows', 'macos', 'linux'));
