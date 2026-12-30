package agent

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/leftovers"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	leftoversPatience = 45 * time.Second
	leftoversLifetime = time.Minute
)

type leftBehind struct {
	worktrees  []leftovers.Worktree
	isComplete bool
}

type leftoverBoard struct {
	looks    *answers[leftBehind]
	scales   leftovers.Scales
	caches   leftovers.Scales
	records  *leftovers.Records
	workedIn workedInBoard
}

func newLeftoverBoard() *leftoverBoard {
	return &leftoverBoard{looks: newAnswers(func(_ leftBehind, failure error) time.Duration {
		if failure != nil {
			return 0
		}
		return leftoversLifetime
	})}
}

func (e *Executor) listLeftovers(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
	_, _ = e.openFolders()
	roots := e.allowed()
	found, err := e.leftBehind.looks.get(ctx, strings.Join(roots, "\x00"), func(ctx context.Context) (leftBehind, error) {
		return e.lookForLeftovers(ctx, roots)
	})
	if err != nil {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the worktrees of this computer could not be read")
	}
	loads := make([]leftovers.Load, 0, len(found.worktrees))
	for _, worktree := range found.worktrees {
		loads = append(loads, leftovers.Load{Folder: worktree.Path, Builds: worktree.Builds})
	}
	weights, isWeighing := e.leftBehind.scales.Of(loads)
	answer := nodelink.AgentLeftovers{Complete: found.isComplete, Weighing: isWeighing, Worktrees: []nodelink.AgentLeftover{}}
	for _, worktree := range found.worktrees {
		told := toLeftover(worktree)
		if weight, isWeighed := weights[worktree.Path]; isWeighed {
			told.SizeBytes = &weight.Bytes
			told.Builds = toBuilds(worktree.BuildsToClear(weight))
			if weight.ChangedAt.After(told.ChangedAt) {
				told.ChangedAt = weight.ChangedAt.UTC()
			}
		}
		answer.Worktrees = append(answer.Worktrees, told)
	}
	removed, err := e.leftBehind.records.List(time.Now())
	if err != nil {
		e.logger.Warn("nobody knows which worktrees were removed", "error", withoutPath(err))
	}
	for _, one := range removed {
		if isAllowed(roots, one.Folder) {
			answer.Removed = append(answer.Removed, nodelink.AgentRemovedLeftover{
				Folder: one.Folder, Repository: one.Repository, Branch: one.Branch, RemovedAt: one.RemovedAt, SizeBytes: one.SizeBytes,
			})
		}
	}
	answer.Caches = e.weighCaches()
	return answer, nil
}

func (e *Executor) weighCaches() []nodelink.BuildCache {
	found := e.cachePlaces()
	loads := make([]leftovers.Load, 0, len(found))
	for _, cache := range found {
		loads = append(loads, leftovers.Load{Folder: cache.Folder})
	}
	weights, _ := e.leftBehind.caches.Of(loads)
	told := make([]nodelink.BuildCache, 0, len(found))
	for _, cache := range found {
		one := nodelink.BuildCache{Kind: cache.Kind, Folder: cache.Folder}
		if weight, isWeighed := weights[cache.Folder]; isWeighed {
			one.SizeBytes = &weight.Bytes
		}
		told = append(told, one)
	}
	return told
}

func (e *Executor) lookForLeftovers(ctx context.Context, roots []string) (leftBehind, error) {
	ctx, cancel := within(ctx, leftoversPatience)
	defer cancel()
	program, found, err := e.findCheckouts(ctx)
	if err != nil {
		return leftBehind{}, err
	}
	worktrees := leftovers.Look(ctx, program, found, func(path string) bool { return isAllowed(roots, path) })
	slices.SortStableFunc(worktrees, func(left, right leftovers.Worktree) int {
		return cmp.Or(left.ChangedAt.Compare(right.ChangedAt), cmp.Compare(left.Path, right.Path))
	})
	most := min(len(worktrees), nodelink.MostAgentLeftovers)
	return leftBehind{worktrees: worktrees[:most], isComplete: found.Complete && most == len(worktrees)}, nil
}

func (e *Executor) knownRepositories() []string {
	var folders []string
	for _, sessionID := range e.worktrees.sessions() {
		if known, found, err := e.worktrees.load(sessionID); err == nil && found && !known.Removed {
			folders = append(folders, known.Repository)
		}
	}
	return folders
}

func toLeftover(worktree leftovers.Worktree) nodelink.AgentLeftover {
	told := nodelink.AgentLeftover{
		Folder: worktree.Path, Repository: worktree.Repository, Branch: worktree.Branch,
		ChangedAt: worktree.ChangedAt.UTC(), Files: worktree.Files, Ignored: worktree.Ignored, IgnoredCount: worktree.IgnoredCount,
		Locked: worktree.Locked, Unread: worktree.Unread,
	}
	if worktree.HasMain {
		told.Commits = &worktree.Unmerged
	}
	return told
}

func toBuilds(builds []leftovers.Build) []nodelink.AgentBuild {
	var told []nodelink.AgentBuild
	for _, build := range builds[:min(len(builds), nodelink.MostAgentBuilds)] {
		told = append(told, nodelink.AgentBuild{Folder: build.Folder, SizeBytes: build.Bytes})
	}
	return told
}
