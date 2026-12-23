-- +goose Up
CREATE TABLE tsync_imports (
    kind text NOT NULL,
    source_id text NOT NULL,
    target_id text NOT NULL,
    outcome text NOT NULL CHECK (outcome IN ('imported', 'present')),
    imported_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (kind, source_id)
);

-- +goose Down
DROP TABLE tsync_imports;
