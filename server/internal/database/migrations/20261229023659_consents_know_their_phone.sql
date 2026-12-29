-- +goose Up
ALTER TABLE consents ADD COLUMN decided_by_id text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE consents DROP COLUMN decided_by_id;
