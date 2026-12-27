-- +goose Up
ALTER TABLE device_configs ADD COLUMN language text NOT NULL DEFAULT '' CHECK (char_length(language) <= 35);

-- +goose Down
ALTER TABLE device_configs DROP COLUMN language;
