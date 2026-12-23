-- +goose Up
ALTER TABLE backup_settings
    ADD COLUMN copies_asked  boolean NOT NULL DEFAULT false,
    ADD COLUMN copies_since  timestamptz,
    ADD COLUMN copies_warned boolean NOT NULL DEFAULT false;

CREATE TABLE backup_copies (
    node_id     text        PRIMARY KEY,
    name        text,
    copied_at   timestamptz,
    problem     text        CHECK (char_length(problem) BETWEEN 1 AND 1000),
    reported_at timestamptz NOT NULL,
    CHECK ((name IS NULL) = (copied_at IS NULL))
);

-- +goose Down
DROP TABLE backup_copies;
ALTER TABLE backup_settings
    DROP COLUMN copies_asked,
    DROP COLUMN copies_since,
    DROP COLUMN copies_warned;
