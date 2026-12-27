package agent

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/node/unfinished"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	unfinishedTimeout  = 15 * time.Second
	unfinishedPatience = 18 * time.Second
	unfinishedLifetime = 10 * time.Second
)

func newUnfinished() *answers[unfinished.Found] {
	return newAnswers(func(unfinished.Found, error) time.Duration { return unfinishedLifetime })
}

func (e *Executor) unfinished(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
	_, _ = e.openFolders()
	roots := e.allowed()
	ctx, cancel := context.WithTimeout(ctx, unfinishedPatience)
	defer cancel()
	program, err := e.git(ctx)
	if err != nil {
		return nodelink.AgentUnfinished{Obstacle: obstacleOf(err), Work: []nodelink.AgentUnfinishedWork{}}, nil
	}
	found, err := e.unpushed.get(ctx, strings.Join(roots, "\x00"), func(ctx context.Context) (unfinished.Found, error) {
		return e.lookForUnfinished(ctx, program, roots), nil
	})
	if err != nil {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the repositories of this computer answer too slowly")
	}
	return e.toUnfinished(found), nil
}

func (e *Executor) toUnfinished(found unfinished.Found) nodelink.AgentUnfinished {
	answer := nodelink.AgentUnfinished{Work: []nodelink.AgentUnfinishedWork{}, MoreBranches: found.MoreBranches, Unread: found.Unread, Complete: found.Complete}
	pushed := e.pushedBefore()
	for _, one := range found.Work {
		before := pushed[one.Mark]
		one.PushedAs, one.LeftOut = before.Branch, before.LeftOut
		answer.Work = append(answer.Work, one.AgentUnfinishedWork)
	}
	return answer
}

func (e *Executor) lookForUnfinished(ctx context.Context, program git.Program, roots []string) unfinished.Found {
	ctx, cancel := context.WithTimeout(ctx, unfinishedTimeout)
	defer cancel()
	search := unfinished.Search{Program: program, Roots: roots, Allowed: func(folder string) bool { return isAllowed(roots, folder) }}
	for _, running := range e.running() {
		if isAllowed(roots, running.directory) {
			search.Folders = append(search.Folders, running.directory)
		}
	}
	return search.Look(ctx)
}
