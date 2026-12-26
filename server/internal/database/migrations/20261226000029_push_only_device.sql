-- +goose Up
ALTER TABLE push_announced ADD COLUMN only_device text NOT NULL DEFAULT '';

CREATE TABLE push_computers (
    device_id text        PRIMARY KEY,
    read_at   timestamptz NOT NULL
);

-- +goose Down
DROP TABLE push_computers;
ALTER TABLE push_announced DROP COLUMN only_device;
