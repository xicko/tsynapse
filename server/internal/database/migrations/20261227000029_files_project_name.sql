-- +goose Up
ALTER TABLE files ADD COLUMN project_name text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE files DROP COLUMN project_name;
