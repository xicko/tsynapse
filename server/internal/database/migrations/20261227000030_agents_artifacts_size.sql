-- +goose Up
ALTER TABLE agent_artifacts ADD COLUMN size_bytes bigint NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE agent_artifacts DROP COLUMN size_bytes;
