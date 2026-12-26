-- +goose Up
CREATE TABLE folders (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    created_at timestamptz NOT NULL
);

CREATE TABLE folder_computers (
    folder_id uuid NOT NULL REFERENCES folders (id) ON DELETE CASCADE,
    node_id text NOT NULL REFERENCES nodes (id) ON DELETE CASCADE,
    path text NOT NULL,
    joining uuid NOT NULL,
    may_hold_files boolean NOT NULL,
    is_kept boolean NOT NULL DEFAULT false,
    problem text,
    added_at timestamptz NOT NULL,
    PRIMARY KEY (folder_id, node_id),
    UNIQUE (node_id, path)
);

CREATE TABLE folder_engines (
    node_id text PRIMARY KEY REFERENCES nodes (id) ON DELETE CASCADE,
    engine_id text,
    port integer,
    problem text
);

-- +goose Down
DROP TABLE folder_engines;
DROP TABLE folder_computers;
DROP TABLE folders;
