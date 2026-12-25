-- +goose Up
ALTER TABLE settings
    ADD COLUMN morning_at text NOT NULL DEFAULT '07:30' CHECK (morning_at ~ '^(([01][0-9]|2[0-3]):[0-5][0-9])?$'),
    ADD COLUMN time_zone text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE settings
    DROP COLUMN time_zone,
    DROP COLUMN morning_at;
