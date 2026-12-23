-- +goose Up
DELETE FROM device_wakes;
ALTER TABLE device_wakes
    ADD COLUMN finished_at timestamptz,
    ADD COLUMN came_online boolean NOT NULL DEFAULT false,
    ADD COLUMN sure boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE device_wakes
    DROP COLUMN finished_at,
    DROP COLUMN came_online,
    DROP COLUMN sure;
