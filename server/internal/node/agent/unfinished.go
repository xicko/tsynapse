package agent

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/unfinished"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	unfinishedTimeout  = 15 * time.Second
	unfinishedPatience = 18 * time.Second
	unfinishedLifetime = 10 * time.Second
)

func newUnfinished() *answers[nodelink.AgentUnfinished] {
	return newAnswers(func(nodelink.AgentUnfinished, error) time.Duration { return unfinishedLifetime })
}

func (e *Executor) unfinished(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
	_, _ = e.openFolders()
	roots := e.allowed()
	ctx, cancel := context.WithTimeout(ctx, unfinishedPatience)
	defer cancel()
	found, err := e.unpushed.get(ctx, strings.Join(roots, "\x00"), func(ctx context.Context) (nodelink.AgentUnfinished, error) {
		return e.lookForUnfinished(ctx, roots), nil
	})
	if err != nil {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the repositories of this computer answer too slowly")
	}
	return found, nil
}

func (e *Executor) lookForUnfinished(ctx context.Context, roots []string) nodelink.AgentUnfinished {
	ctx, cancel := context.WithTimeout(ctx, unfinishedTimeout)
	defer cancel()
	program, err := e.git(ctx)
	if err != nil {
		return nodelink.AgentUnfinished{Obstacle: obstacleOf(err), Work: []nodelink.AgentUnfinishedWork{}}
	}
	search := unfinished.Search{Program: program, Roots: roots, Allowed: func(folder string) bool { return isAllowed(roots, folder) }}
	for _, running := range e.running() {
		if isAllowed(roots, running.directory) {
			search.Folders = append(search.Folders, running.directory)
		}
	}
	return search.Look(ctx)
}
