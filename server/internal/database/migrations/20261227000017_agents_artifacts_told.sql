-- +goose Up
ALTER TABLE agent_artifacts ADD COLUMN told_at timestamptz;
ALTER TABLE agent_artifacts ADD COLUMN reminded_at timestamptz;

-- +goose Down
ALTER TABLE agent_artifacts DROP COLUMN reminded_at;
ALTER TABLE agent_artifacts DROP COLUMN told_at;
