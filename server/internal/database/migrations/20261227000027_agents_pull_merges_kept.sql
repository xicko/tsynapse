-- +goose Up
ALTER TABLE agent_pull_merges ADD COLUMN kept_by_github integer NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE agent_pull_merges DROP COLUMN kept_by_github;
