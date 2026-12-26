-- +goose Up
ALTER TABLE device_configs ADD COLUMN character text NOT NULL DEFAULT '' CHECK (char_length(character) <= 32);

-- +goose Down
ALTER TABLE device_configs DROP COLUMN character;
