package leftovers

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/checkouts"
	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/node/processes"
)

const quietFor = 24 * time.Hour

type Reason string

const (
	SurelyDone      Reason = ""
	Locked          Reason = "locked"
	Unreadable      Reason = "unreadable"
	MainBranch      Reason = "main branch"
	NotCommitted    Reason = "files that are not committed"
	IgnoredFiles    Reason = "files that Git ignores"
	HiddenFiles     Reason = "files that Git does not compare"
	NoMainBranch    Reason = "no main branch to compare with"
	NotMerged       Reason = "commits that are not merged"
	Unfinished      Reason = "a rebase, merge or search that waits"
	CannotBeRemoved Reason = "files that this user may not remove"
	ChangedLately   Reason = "changed in the last 24 hours"
	InUse           Reason = "a program runs in it"
)

var ErrChanged = errors.New("somebody works in this worktree again")

func MayRemove() bool { return runtime.GOOS != "windows" }

func Done(ctx context.Context, program git.Program, found checkouts.Found, isAllowed func(path string) bool, now time.Time) []Worktree {
	quiet := func(checkout git.Checkout) bool { return !checkout.Locked && isQuiet(checkout, now) }
	var done []Worktree
	for _, worktree := range lookAt(ctx, program, candidates(found, isAllowed, quiet)) {
		if reason, err := worktree.WhyItStays(ctx, program, now); err == nil && reason == SurelyDone {
			done = append(done, worktree)
		}
	}
	return done
}

func (w *Worktree) WhyItStays(ctx context.Context, program git.Program, now time.Time) (Reason, error) {
	if reason := w.holds(); reason != SurelyDone {
		return reason, nil
	}
	for _, one := range []struct {
		reason  Reason
		isGiven func() (bool, error)
	}{
		{MainBranch, func() (bool, error) { return program.IsMainBranch(ctx, w.Path, w.Branch) }},
		{Unfinished, func() (bool, error) { return program.IsInTheMiddle(ctx, w.Path) }},
		{HiddenFiles, func() (bool, error) { return program.HidesFiles(ctx, w.Path) }},
	} {
		if isGiven, err := one.isGiven(); err != nil || isGiven {
			return one.reason, err
		}
	}
	weight, err := weigh(ctx, Load{Folder: w.Path})
	w.Bytes = weight.Bytes
	switch {
	case err != nil:
		return Unreadable, err
	case weight.Holds:
		return CannotBeRemoved, nil
	case !isQuiet(w.Checkout, now) || now.Sub(weight.ChangedAt) < quietFor:
		return ChangedLately, nil
	}
	user, err := processes.Inside(ctx, w.Path)
	if err != nil || user != "" {
		return InUse, err
	}
	return SurelyDone, nil
}

func (w *Worktree) holds() Reason {
	switch {
	case w.Main || w.Gone || w.Unread || w.Commit == "":
		return Unreadable
	case w.Locked:
		return Locked
	case w.Files > 0:
		return NotCommitted
	case w.IgnoredCount > 0:
		return IgnoredFiles
	case !w.HasMain:
		return NoMainBranch
	case w.Unmerged+w.Loose+w.Commits > 0:
		return NotMerged
	}
	return SurelyDone
}

func Remove(ctx context.Context, program git.Program, worktree Worktree) error {
	if !MayRemove() {
		return errors.ErrUnsupported
	}
	if err := worktree.look(ctx, program); err != nil {
		return err
	}
	if worktree.holds() != SurelyDone {
		return ErrChanged
	}
	err := program.RemoveCleanWorktree(ctx, git.Worktree{Path: worktree.Path, Repository: worktree.Repository})
	if errors.Is(err, git.ErrNotClean) {
		return errors.Join(ErrChanged, err)
	}
	if err != nil {
		return err
	}
	if worktree.Branch == "" {
		return nil
	}
	if _, err := program.RemoveBranchAt(ctx, worktree.Repository, worktree.Branch, worktree.Commit); err != nil {
		return fmt.Errorf("the worktree is gone, but not its branch: %w", err)
	}
	return nil
}
