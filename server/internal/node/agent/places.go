package agent

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/node/repositories"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	placesPatience = 8 * time.Second
	belowPatience  = time.Second
)

var anyBelow = repositories.Limits{Depth: 3, Entries: 5_000, Results: 1}

func (e *Executor) places(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentPlacesAsk
	if err := json.Unmarshal(body, &asked); err != nil || len(asked.Folders) > nodelink.MostAgentPlaces {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the folders are not valid")
	}
	ctx, cancel := context.WithTimeout(ctx, placesPatience)
	defer cancel()
	_, _ = e.openFolders()
	answer := nodelink.AgentPlaces{Places: []nodelink.AgentPlace{}}
	program, err := e.git(ctx)
	if err != nil {
		return answer, nil
	}
	roots := e.allowed()
	for _, folder := range asked.Folders {
		place, isKnown := placeOf(ctx, program, roots, folder)
		if ctx.Err() != nil {
			break
		}
		if isKnown {
			answer.Places = append(answer.Places, place)
		}
	}
	return answer, nil
}

func placeOf(ctx context.Context, program git.Program, roots []string, folder string) (nodelink.AgentPlace, bool) {
	nearest, isThere := nearestFolder(folder)
	directory, err := allowedDirectory(roots, nearest)
	if err != nil {
		return nodelink.AgentPlace{Folder: folder, Kind: nodelink.PlaceGone}, !isThere
	}
	home, err := program.Home(ctx, directory)
	switch {
	case err == nil:
		return nodelink.AgentPlace{Folder: folder, Kind: nodelink.PlaceRepository, Main: home.Main, Remote: home.Remote, Apart: home.IsApart}, true
	case !errors.Is(err, git.ErrNoRepository):
		return nodelink.AgentPlace{}, false
	case !isThere:
		return nodelink.AgentPlace{Folder: folder, Kind: nodelink.PlaceGone}, true
	case holdsRepositories(ctx, directory):
		return nodelink.AgentPlace{Folder: folder, Kind: nodelink.PlaceSeveral}, true
	default:
		return nodelink.AgentPlace{Folder: folder, Kind: nodelink.PlaceFolder, Main: directory}, true
	}
}

func nearestFolder(folder string) (nearest string, isThere bool) {
	nearest = filepath.Clean(folder)
	for isThere = true; ; isThere = false {
		_, err := os.Stat(nearest)
		above := filepath.Dir(nearest)
		if !errors.Is(err, fs.ErrNotExist) || above == nearest {
			return nearest, isThere
		}
		nearest = above
	}
}

func holdsRepositories(ctx context.Context, directory string) bool {
	ctx, cancel := context.WithTimeout(ctx, belowPatience)
	defer cancel()
	return len(repositories.Find(ctx, []string{directory}, anyBelow).Repositories) > 0
}
