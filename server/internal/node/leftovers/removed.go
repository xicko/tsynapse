package leftovers

import (
	"context"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/git"
)

type Removed struct {
	Folder     string    `json:"folder"`
	Repository string    `json:"repository"`
	Branch     string    `json:"branch,omitempty"`
	Commit     string    `json:"commit"`
	RemovedAt  time.Time `json:"removedAt"`
	SizeBytes  int64     `json:"sizeBytes"`
}

func RemovedFrom(worktree Worktree, now time.Time) Removed {
	return Removed{Folder: worktree.Path, Repository: worktree.Repository, Branch: worktree.Branch, Commit: worktree.Commit, RemovedAt: now.UTC(), SizeBytes: worktree.Bytes}
}

func BringBack(ctx context.Context, program git.Program, directory string, removed Removed) error {
	wanted := git.Worktree{Folder: removed.Folder, Path: removed.Folder, Repository: removed.Repository, Branch: removed.Branch}
	return program.BringBackWorktree(ctx, directory, wanted, removed.Commit)
}
