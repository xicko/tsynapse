-- +goose Up
ALTER TABLE push_tokens
    ADD COLUMN seal_key bytea CHECK (octet_length(seal_key) = 32);

-- +goose Down
ALTER TABLE push_tokens DROP COLUMN seal_key;
