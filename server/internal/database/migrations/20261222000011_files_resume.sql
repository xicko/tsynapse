-- +goose Up
ALTER TABLE files ADD COLUMN hash_state bytea;

CREATE TABLE file_store (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    id uuid NOT NULL DEFAULT gen_random_uuid()
);

INSERT INTO file_store DEFAULT VALUES;

-- +goose Down
DROP TABLE file_store;

ALTER TABLE files DROP COLUMN hash_state;
