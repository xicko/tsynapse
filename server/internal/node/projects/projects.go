package projects

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/user"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/repositories"
	"github.com/xicko/tsynapse/server/internal/node/tools"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	patience       = 4500 * time.Millisecond
	searchPatience = 2 * time.Second
)

func Handle(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
	account, err := user.Current()
	if err != nil {
		return nil, fmt.Errorf("find the account of this node: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	answers := make(chan nodelink.TerminalProjects, 1)
	go func() { answers <- below(ctx, account.HomeDir, isInstalled) }()
	select {
	case answer := <-answers:
		return answer, nil
	case <-ctx.Done():
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the disk of this computer answers too slowly")
	}
}

func isInstalled(ctx context.Context, program string) bool {
	_, err := tools.Find(ctx, program)
	return err == nil
}

func below(ctx context.Context, home string, has func(context.Context, string) bool) nodelink.TerminalProjects {
	searching, cancel := context.WithTimeout(ctx, searchPatience)
	defer cancel()
	found := repositories.Find(searching, []string{home}, repositories.Usual())
	answer := nodelink.TerminalProjects{Projects: []nodelink.TerminalProject{}, Complete: found.Complete}
	known := map[string]bool{}
	for _, repository := range found.Repositories {
		known[repository.Path] = true
	}
	installed, room := map[string]bool{}, nodelink.MostProjectTasks
	for _, repository := range found.Repositories {
		owner := repositories.Around(repository.Path)
		if owner != repository.Path && known[owner] {
			continue
		}
		var usable []nodelink.ProjectTask
		for _, group := range named(repository.Path) {
			if len(group.tasks) == 0 {
				continue
			}
			if _, isAsked := installed[group.program]; !isAsked {
				installed[group.program] = has(ctx, group.program)
			}
			if installed[group.program] {
				usable = append(usable, group.tasks...)
			}
		}
		if len(usable) == 0 {
			continue
		}
		if len(answer.Projects) == nodelink.MostProjects || room == 0 || ctx.Err() != nil {
			answer.Complete = false
			break
		}
		if len(usable) > room {
			usable, answer.Complete = usable[:room], false
		}
		known[owner] = true
		room -= len(usable)
		answer.Projects = append(answer.Projects, nodelink.TerminalProject{Folder: repository.Path, Tasks: usable})
	}
	return answer
}

type group struct {
	program string
	tasks   []nodelink.ProjectTask
}

func named(folder string) []group {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil
	}
	defer func() { _ = root.Close() }()
	return []group{scripts(root), targets(root), recipes(root), services(root)}
}
