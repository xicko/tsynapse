-- +goose Up
ALTER TABLE settings ADD COLUMN rings_on_phone_in_use boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE settings DROP COLUMN rings_on_phone_in_use;
