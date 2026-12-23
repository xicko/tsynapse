-- +goose Up
CREATE TABLE file_groups (
    id uuid PRIMARY KEY,
    device_id text NOT NULL,
    recipient_id text,
    key text NOT NULL CHECK (char_length(key) BETWEEN 8 AND 64),
    name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 255),
    expected_count integer NOT NULL CHECK (expected_count BETWEEN 1 AND 500),
    arrived_count integer NOT NULL DEFAULT 0,
    told_count integer NOT NULL DEFAULT 0,
    arrived_at timestamptz,
    created_at timestamptz NOT NULL,
    deleted_at timestamptz,
    UNIQUE (device_id, key)
);

ALTER TABLE files
    ADD COLUMN group_id uuid REFERENCES file_groups (id),
    ADD COLUMN folder text NOT NULL DEFAULT '' CHECK (char_length(folder) <= 1024);

CREATE INDEX files_group_idx ON files (group_id, id) WHERE group_id IS NOT NULL;

ALTER TABLE file_arrivals
    ADD COLUMN group_key text,
    ADD COLUMN group_name text,
    ADD COLUMN group_count integer;

-- +goose Down
ALTER TABLE file_arrivals
    DROP COLUMN group_count,
    DROP COLUMN group_name,
    DROP COLUMN group_key;

DROP INDEX files_group_idx;

ALTER TABLE files
    DROP COLUMN folder,
    DROP COLUMN group_id;

DROP TABLE file_groups;
