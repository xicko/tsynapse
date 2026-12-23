-- +goose Up
ALTER TABLE nodes ADD COLUMN removed_at timestamptz;

-- +goose Down
ALTER TABLE nodes DROP COLUMN removed_at;
