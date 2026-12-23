-- +goose Up
ALTER TABLE devices ADD COLUMN key_expired boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE devices DROP COLUMN key_expired;
