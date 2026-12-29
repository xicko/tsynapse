-- +goose Up
ALTER TABLE consents ADD COLUMN lasts_seconds bigint NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE consents DROP COLUMN lasts_seconds;
