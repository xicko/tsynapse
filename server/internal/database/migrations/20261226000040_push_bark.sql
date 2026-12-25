-- +goose Up
ALTER TABLE push_tokens
    DROP CONSTRAINT push_tokens_provider_check,
    ADD CONSTRAINT push_tokens_provider_check CHECK (provider IN ('fcm', 'bark')),
    ADD COLUMN address text NOT NULL DEFAULT '',
    ADD COLUMN mirrored boolean NOT NULL DEFAULT false,
    ADD CONSTRAINT push_tokens_address_check CHECK ((provider = 'bark') = (address <> ''));

-- +goose Down
DELETE FROM push_tokens WHERE provider = 'bark';
ALTER TABLE push_tokens
    DROP CONSTRAINT push_tokens_address_check,
    DROP CONSTRAINT push_tokens_provider_check,
    ADD CONSTRAINT push_tokens_provider_check CHECK (provider IN ('fcm')),
    DROP COLUMN address,
    DROP COLUMN mirrored;
