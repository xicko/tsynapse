-- +goose Up
ALTER TABLE notification_senders
    ADD COLUMN codes_hidden boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE notification_senders
    DROP COLUMN codes_hidden;
