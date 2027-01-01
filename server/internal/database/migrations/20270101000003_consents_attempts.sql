-- +goose Up
ALTER TABLE consents ADD COLUMN attempt text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE consents DROP COLUMN attempt;
