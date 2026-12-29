-- +goose Up
ALTER TABLE notification_rules ADD COLUMN only_collects boolean NOT NULL DEFAULT false;

-- +goose Down
DELETE FROM notification_rules WHERE only_collects;
ALTER TABLE notification_rules DROP COLUMN only_collects;
