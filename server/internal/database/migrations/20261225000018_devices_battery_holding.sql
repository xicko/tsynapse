-- +goose Up
ALTER TABLE device_batteries ADD COLUMN holding boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE device_batteries DROP COLUMN holding;
