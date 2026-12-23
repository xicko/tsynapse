-- +goose Up
CREATE TABLE terminals (
    id         uuid        PRIMARY KEY,
    node_id    text        NOT NULL,
    owner      text        NOT NULL,
    directory  text        NOT NULL,
    created_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE terminals;
