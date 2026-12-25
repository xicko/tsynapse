-- +goose Up
CREATE TABLE tags (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    name text NOT NULL,
    code_hash bytea NOT NULL UNIQUE,
    action jsonb NOT NULL,
    last_tapped_at timestamptz,
    created_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE tags;
