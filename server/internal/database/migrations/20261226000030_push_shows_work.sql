-- +goose Up
ALTER TABLE push_tokens
    ADD COLUMN shows_work boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE push_tokens DROP COLUMN shows_work;
