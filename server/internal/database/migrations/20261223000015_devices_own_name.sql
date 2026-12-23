-- +goose Up
ALTER TABLE device_configs ADD COLUMN name text CHECK (char_length(name) BETWEEN 1 AND 64);

-- +goose Down
ALTER TABLE device_configs DROP COLUMN name;
