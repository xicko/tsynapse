-- +goose Up
ALTER TABLE device_configs ADD COLUMN always_on boolean;

-- +goose Down
ALTER TABLE device_configs DROP COLUMN always_on;
