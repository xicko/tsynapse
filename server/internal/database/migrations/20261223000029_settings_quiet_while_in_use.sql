-- +goose Up
ALTER TABLE settings ADD COLUMN quiet_while_in_use boolean NOT NULL DEFAULT true;

-- +goose Down
ALTER TABLE settings DROP COLUMN quiet_while_in_use;
