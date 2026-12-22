-- +goose Up
ALTER TABLE nodes DROP COLUMN connected;

-- +goose Down
ALTER TABLE nodes ADD COLUMN connected boolean NOT NULL DEFAULT false;
ALTER TABLE nodes ALTER COLUMN connected DROP DEFAULT;
