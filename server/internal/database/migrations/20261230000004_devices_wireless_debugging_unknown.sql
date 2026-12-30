-- +goose Up
ALTER TABLE devices ADD COLUMN wireless_debugging_may_be_on boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE devices DROP COLUMN wireless_debugging_may_be_on;
