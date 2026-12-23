-- +goose Up
ALTER TABLE files
    ADD COLUMN recipient_id text,
    ADD COLUMN delivered_at timestamptz,
    ADD COLUMN delivery_problem text CHECK (char_length(delivery_problem) <= 300),
    ADD CONSTRAINT files_delivery_check CHECK (recipient_id IS NOT NULL OR (delivered_at IS NULL AND delivery_problem IS NULL));

CREATE INDEX files_waiting_idx ON files (recipient_id, id) WHERE recipient_id IS NOT NULL AND delivered_at IS NULL;

-- +goose Down
DROP INDEX files_waiting_idx;

ALTER TABLE files
    DROP CONSTRAINT files_delivery_check,
    DROP COLUMN delivery_problem,
    DROP COLUMN delivered_at,
    DROP COLUMN recipient_id;
