-- +goose Up
ALTER TABLE file_groups ADD COLUMN arrived_files uuid[] NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE file_groups DROP COLUMN arrived_files;
