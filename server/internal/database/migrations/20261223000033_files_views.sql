-- +goose Up
ALTER TABLE files
    ADD COLUMN view_type text,
    ADD COLUMN has_thumbnail boolean;

CREATE TABLE file_thumbnails (
    file_id uuid PRIMARY KEY REFERENCES files (id) ON DELETE CASCADE,
    content bytea NOT NULL,
    created_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE file_thumbnails;
ALTER TABLE files
    DROP COLUMN has_thumbnail,
    DROP COLUMN view_type;
