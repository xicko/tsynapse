-- +goose Up
CREATE TABLE push_withdrawn (
    key          text        PRIMARY KEY,
    id           uuid        NOT NULL UNIQUE DEFAULT uuidv7(),
    withdrawn_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE push_withdrawn;
