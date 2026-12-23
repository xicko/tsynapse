-- +goose Up
ALTER TABLE nodes ADD COLUMN unavailable jsonb NOT NULL DEFAULT '[]';

-- +goose Down
ALTER TABLE nodes DROP COLUMN unavailable;
