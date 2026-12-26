package checkouts

import (
	"context"
	"path/filepath"
	"slices"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/node/repositories"
)

const askedAtOnce = 4

type Repository struct {
	Path      string
	ChangedAt time.Time
	Checkouts []git.Checkout
	Unread    bool
}

type Found struct {
	Repositories []Repository
	Complete     bool
}

func Find(ctx context.Context, program git.Program, roots, folders []string) Found {
	below := repositories.Find(ctx, roots, repositories.Usual())
	tops := make([]string, 0, len(below.Repositories)+len(folders))
	for _, repository := range below.Repositories {
		tops = append(tops, repository.Path)
	}
	for _, folder := range folders {
		if top, isInside := repositories.Top(folder); isInside {
			tops = append(tops, top)
		}
	}
	found := Found{Complete: below.Complete}
	known := map[string]bool{}
	var asked []string
	for _, top := range tops {
		if path := realPath(repositories.Around(top)); !known[path] {
			known[path] = true
			asked = append(asked, top)
			found.Repositories = append(found.Repositories, Repository{Path: path})
		}
	}
	found.read(ctx, program, asked)
	slices.SortStableFunc(found.Repositories, func(left, right Repository) int { return right.ChangedAt.Compare(left.ChangedAt) })
	return found
}

func (f *Found) read(ctx context.Context, program git.Program, tops []string) {
	var group errgroup.Group
	group.SetLimit(askedAtOnce)
	for index, top := range tops {
		repository := &f.Repositories[index]
		group.Go(func() error {
			repository.ChangedAt, _ = repositories.LastChange(top)
			checkouts, err := program.Checkouts(ctx, top)
			repository.Checkouts, repository.Unread = checkouts, err != nil
			for _, checkout := range checkouts {
				if changedAt, isThere := repositories.LastChange(checkout.Path); isThere && changedAt.After(repository.ChangedAt) {
					repository.ChangedAt = changedAt
				}
			}
			return err
		})
	}
	if group.Wait() != nil {
		f.Complete = false
	}
}

func realPath(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}
