-- +goose Up
ALTER TABLE settings ADD COLUMN remove_done_worktrees boolean NOT NULL DEFAULT true;

-- +goose Down
ALTER TABLE settings DROP COLUMN remove_done_worktrees;
