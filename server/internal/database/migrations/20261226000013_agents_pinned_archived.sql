-- +goose Up
ALTER TABLE agent_sessions RENAME COLUMN kept TO pinned;
ALTER TABLE agent_sessions ADD COLUMN archived boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE agent_sessions DROP COLUMN archived;
ALTER TABLE agent_sessions RENAME COLUMN pinned TO kept;
