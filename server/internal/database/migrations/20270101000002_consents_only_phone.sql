-- +goose Up
ALTER TABLE consents ADD COLUMN only_phone boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE consents DROP COLUMN only_phone;
