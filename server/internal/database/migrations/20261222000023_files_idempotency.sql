-- +goose Up
ALTER TABLE files ADD COLUMN idempotency_key text CHECK (char_length(idempotency_key) BETWEEN 8 AND 64);

CREATE INDEX files_idempotency_idx ON files (device_id, idempotency_key) WHERE idempotency_key IS NOT NULL;

-- +goose Down
DROP INDEX files_idempotency_idx;

ALTER TABLE files DROP COLUMN idempotency_key;
