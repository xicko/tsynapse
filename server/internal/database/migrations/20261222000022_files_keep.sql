-- +goose Up
ALTER TABLE files ADD COLUMN keep_seconds bigint CHECK (keep_seconds > 0);

-- +goose Down
ALTER TABLE files DROP COLUMN keep_seconds;
