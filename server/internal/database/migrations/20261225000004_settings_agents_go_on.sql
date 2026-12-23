-- +goose Up
ALTER TABLE settings ADD COLUMN agents_go_on boolean NOT NULL DEFAULT true;

-- +goose Down
ALTER TABLE settings DROP COLUMN agents_go_on;
