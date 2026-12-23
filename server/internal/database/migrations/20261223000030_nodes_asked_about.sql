-- +goose Up
ALTER TABLE nodes ADD COLUMN asked_about text[] NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE nodes DROP COLUMN asked_about;
