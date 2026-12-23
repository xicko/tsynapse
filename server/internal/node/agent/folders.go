package agent

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/repositories"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	searchTimeout  = 2 * time.Second
	searchPatience = 5 * time.Second
	searchLifetime = time.Minute
)

func newRepositories() *answers[nodelink.AgentFolders] {
	return newAnswers(func(nodelink.AgentFolders, error) time.Duration { return searchLifetime })
}

func (e *Executor) folders(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
	_, _ = e.openFolders()
	roots := e.allowed()
	ctx, cancel := context.WithTimeout(ctx, searchPatience)
	defer cancel()
	found, err := e.repositories.get(ctx, strings.Join(roots, "\x00"), func(ctx context.Context) (nodelink.AgentFolders, error) {
		return search(ctx, roots), nil
	})
	if err != nil {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the folders of this computer answer too slowly")
	}
	return found, nil
}

func search(ctx context.Context, roots []string) nodelink.AgentFolders {
	ctx, cancel := context.WithTimeout(ctx, searchTimeout)
	defer cancel()
	found := repositories.Find(ctx, roots, repositories.Usual())
	answer := nodelink.AgentFolders{Roots: roots, Folders: []nodelink.AgentFolder{}, Complete: found.Complete}
	for _, repository := range found.Repositories {
		if directory, err := allowedDirectory(roots, repository.Path); err == nil {
			answer.Folders = append(answer.Folders, nodelink.AgentFolder{Path: directory, ChangedAt: repository.ChangedAt.UTC()})
		}
	}
	return answer
}
