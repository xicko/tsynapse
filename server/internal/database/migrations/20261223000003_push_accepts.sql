-- +goose Up
ALTER TABLE push_tokens
    ADD COLUMN accepts text NOT NULL DEFAULT 'notification' CHECK (accepts IN ('notification', 'data'));

-- +goose Down
ALTER TABLE push_tokens DROP COLUMN accepts;
