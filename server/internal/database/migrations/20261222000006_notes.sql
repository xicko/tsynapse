-- +goose Up
CREATE TABLE notes (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    device_id text NOT NULL,
    device_name text NOT NULL,
    body text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 20000),
    created_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE notes;
