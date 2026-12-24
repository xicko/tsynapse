-- +goose Up
ALTER TABLE agent_sessions
    ADD COLUMN worktree_from text NOT NULL DEFAULT '',
    ADD COLUMN worktree_directory text NOT NULL DEFAULT '',
    ADD COLUMN worktree_branch text NOT NULL DEFAULT '',
    ADD COLUMN worktree_removed boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE agent_sessions
    DROP COLUMN worktree_removed,
    DROP COLUMN worktree_branch,
    DROP COLUMN worktree_directory,
    DROP COLUMN worktree_from;
