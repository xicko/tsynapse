-- +goose Up
CREATE TABLE notes_direct (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    device_id text NOT NULL,
    device_name text NOT NULL,
    recipient_id text NOT NULL,
    recipient_name text NOT NULL,
    body text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 20000),
    created_at timestamptz NOT NULL,
    idempotency_key text CHECK (char_length(idempotency_key) BETWEEN 8 AND 64),
    delivered_at timestamptz,
    CHECK (device_id <> recipient_id)
);

CREATE INDEX notes_direct_chat_idx ON notes_direct (least(device_id, recipient_id), greatest(device_id, recipient_id), id DESC);

CREATE UNIQUE INDEX notes_direct_idempotency_idx ON notes_direct (device_id, idempotency_key) WHERE idempotency_key IS NOT NULL;

-- +goose Down
DROP TABLE notes_direct;
