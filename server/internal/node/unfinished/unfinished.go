package unfinished

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/node/checkouts"
	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	atOnce         = 4
	mostWork       = 500
	mostBranches   = 20
	folderPatience = 8 * time.Second
	scratchFolder  = "tsyn-unfinished-"
)

type Search struct {
	Program git.Program
	Roots   []string
	Folders []string
	Allowed func(folder string) bool
}

type Work struct {
	nodelink.AgentUnfinishedWork

	Mark string
}

type Found struct {
	Work         []Work
	MoreBranches int64
	Unread       []string
	Complete     bool
}

func (s Search) Look(ctx context.Context) Found {
	found := checkouts.Find(ctx, s.Program, s.Roots, s.Folders)
	repositories := make([]*repository, 0, len(found.Repositories))
	for _, one := range found.Repositories {
		inside := slices.DeleteFunc(slices.Clone(one.Checkouts), func(checkout git.Checkout) bool { return checkout.Gone || !s.Allowed(checkout.Path) })
		if one.Unread || len(inside) > 0 {
			repositories = append(repositories, &repository{path: one.Path, checkouts: inside, isWhole: s.Allowed(one.Path)})
		}
	}
	inTurn(repositories, func(one *repository) { one.readTips(ctx, s.Program) })

	answer := Found{Complete: found.Complete}
	var places []*place
	for _, one := range repositories {
		if !one.isRead {
			answer.Unread = append(answer.Unread, one.path)
			answer.Complete = false
			continue
		}
		some, more := one.places()
		places = append(places, some...)
		answer.MoreBranches += more
	}
	inTurn(places, func(one *place) { one.count(ctx, s.Program) })
	for _, one := range places {
		if !one.isReached {
			answer.Complete = false
		}
		if one.isUnfinished() {
			answer.Work = append(answer.Work, one.work)
		}
	}
	slices.SortFunc(answer.Work, func(left, right Work) int {
		return cmp.Or(
			right.ChangedAt.Compare(left.ChangedAt),
			strings.Compare(left.Repository, right.Repository), strings.Compare(left.Folder, right.Folder), strings.Compare(left.Branch, right.Branch),
		)
	})
	if len(answer.Work) > mostWork {
		answer.Work, answer.Complete = answer.Work[:mostWork], false
	}
	return answer
}

func inTurn[T any](all []T, do func(one T)) {
	var group errgroup.Group
	group.SetLimit(atOnce)
	for _, one := range all {
		group.Go(func() error {
			do(one)
			return nil
		})
	}
	_ = group.Wait()
}
