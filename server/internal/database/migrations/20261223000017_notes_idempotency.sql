-- +goose Up
ALTER TABLE notes ADD COLUMN idempotency_key text CHECK (char_length(idempotency_key) BETWEEN 8 AND 64);

CREATE UNIQUE INDEX notes_idempotency_idx ON notes (device_id, idempotency_key) WHERE idempotency_key IS NOT NULL;

-- +goose Down
DROP INDEX notes_idempotency_idx;

ALTER TABLE notes DROP COLUMN idempotency_key;
