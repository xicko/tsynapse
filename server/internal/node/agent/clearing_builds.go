package agent

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/node/leftovers"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var (
	errNoBuilds       = nodelink.Errorf(nodelink.CodeInvalid, "the build folders to delete are not valid")
	errBuildsChanged  = nodelink.Errorf(nodelink.CodeInvalid, "the build folders are not as you saw them. Nothing was deleted")
	errBuiltLately    = nodelink.Errorf(nodelink.CodeInvalid, "something was built there in the last 10 minutes. Nothing was deleted")
	errAgentIsThere   = nodelink.Errorf(nodelink.CodeInvalid, "an agent is working there. Nothing was deleted")
	errBuildsNotKnown = nodelink.Errorf(nodelink.CodeUnavailable, "the build folders could not be deleted, or not all of them")
)

func (e *Executor) clearBuilds(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var wanted nodelink.AgentBuildsToClear
	if err := json.Unmarshal(body, &wanted); err != nil || len(wanted.Builds) == 0 || len(wanted.Builds) > nodelink.MostAgentBuilds {
		return nil, errNoBuilds
	}
	ctx, cancel := within(context.WithoutCancel(ctx), clearPatience)
	defer cancel()
	release, err := e.worktrees.take(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	program, worktree, err := e.findWorktree(ctx, wanted.Folder)
	if err != nil {
		return nil, err
	}
	if slices.ContainsFunc(e.running(), func(open *session) bool { return contains(worktree.Path, open.directory) }) {
		return nil, errAgentIsThere
	}
	defer func() {
		e.leftBehind.looks.forget()
		e.leftBehind.scales.Forget(worktree.Path)
	}()
	bytes, err := leftovers.ClearBuilds(ctx, program, worktree, slices.Compact(slices.Sorted(slices.Values(wanted.Builds))), time.Now())
	var inUse *leftovers.InUseError
	switch {
	case errors.As(err, &inUse):
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "%s is running there. Nothing was deleted", inUse.Program)
	case errors.Is(err, leftovers.ErrBuildsChanged):
		return nil, errBuildsChanged
	case errors.Is(err, leftovers.ErrBuiltLately):
		return nil, errBuiltLately
	case err != nil:
		e.logger.Warn("the builds of a worktree are not deleted", "error", withoutPath(err))
		return nil, errBuildsNotKnown
	}
	return nodelink.AgentBuildsCleared{SizeBytes: bytes}, nil
}

func (e *Executor) findWorktree(ctx context.Context, folder string) (git.Program, leftovers.Worktree, error) {
	program, found, err := e.findCheckouts(ctx)
	if err != nil {
		e.logger.Warn("the worktrees are not found", "error", withoutPath(err))
		return git.Program{}, leftovers.Worktree{}, errBuildsNotKnown
	}
	roots := e.allowed()
	for _, repository := range found.Repositories {
		for _, checkout := range repository.Checkouts {
			if checkout.Path == folder && !checkout.Main && !checkout.Gone && isAllowed(roots, folder) && isAllowed(roots, repository.Path) {
				return program, leftovers.Worktree{Checkout: checkout, Repository: repository.Path}, nil
			}
		}
	}
	return git.Program{}, leftovers.Worktree{}, errBuildsChanged
}
