-- +goose Up
ALTER TABLE agent_artifacts ADD COLUMN starred_at timestamptz;

-- +goose Down
ALTER TABLE agent_artifacts DROP COLUMN starred_at;
