-- +goose Up
ALTER TABLE files
    ADD COLUMN preview_id uuid UNIQUE,
    ADD COLUMN preview_bytes bigint,
    ADD COLUMN preview_sha256 bytea,
    ADD CONSTRAINT files_preview_check CHECK (num_nonnulls(preview_id, preview_bytes, preview_sha256) IN (0, 3));

-- +goose Down
ALTER TABLE files
    DROP COLUMN preview_sha256,
    DROP COLUMN preview_bytes,
    DROP COLUMN preview_id;
