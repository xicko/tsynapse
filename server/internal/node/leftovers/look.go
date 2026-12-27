package leftovers

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/node/checkouts"
	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/node/repositories"
)

const (
	lookedAtOnce    = 2
	patienceForEach = 20 * time.Second
	ownFolder       = "tsyn-left-"
)

var errOtherRepository = errors.New("this folder belongs to another repository")

type Worktree struct {
	git.Checkout
	git.Left

	Repository string
	ChangedAt  time.Time
	Unmerged   int64
	HasMain    bool
	Unread     bool
}

func Look(ctx context.Context, program git.Program, found checkouts.Found, isAllowed func(path string) bool) []Worktree {
	var worktrees []Worktree
	for _, repository := range found.Repositories {
		for _, checkout := range repository.Checkouts {
			if !checkout.Main && !checkout.Gone && isAllowed(checkout.Path) && isAllowed(repository.Path) {
				worktrees = append(worktrees, Worktree{Checkout: checkout, Repository: repository.Path})
			}
		}
	}
	var group errgroup.Group
	group.SetLimit(lookedAtOnce)
	for index := range worktrees {
		group.Go(func() error {
			ctx, cancel := context.WithTimeout(ctx, patienceForEach)
			defer cancel()
			worktrees[index].Unread = worktrees[index].look(ctx, program) != nil
			return nil
		})
	}
	_ = group.Wait()
	return worktrees
}

func (w *Worktree) look(ctx context.Context, program git.Program) (err error) {
	if repository, err := filepath.EvalSymlinks(repositories.Around(w.Path)); err != nil || repository != w.Repository {
		return errors.Join(errOtherRepository, err)
	}
	w.ChangedAt, _ = repositories.LastChange(w.Path)
	directory, err := os.MkdirTemp("", ownFolder)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(directory)) }()
	w.Left, err = program.LookAtWorktree(ctx, directory, git.Worktree{Path: w.Path, Repository: w.Repository, Branch: w.Branch})
	if err != nil {
		return err
	}
	w.Unmerged, w.HasMain, err = program.CountUnmerged(ctx, w.Path, w.Commit)
	return err
}
