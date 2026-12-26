-- +goose Up
ALTER TABLE nodes
    ADD COLUMN disks jsonb NOT NULL DEFAULT '[]',
    ADD COLUMN disks_at timestamptz;

-- +goose Down
ALTER TABLE nodes
    DROP COLUMN disks,
    DROP COLUMN disks_at;
