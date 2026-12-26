-- +goose Up
ALTER TABLE notifications
    ADD COLUMN answerable boolean NOT NULL DEFAULT false,
    ADD COLUMN buttons jsonb;

-- +goose Down
ALTER TABLE notifications
    DROP COLUMN answerable,
    DROP COLUMN buttons;
