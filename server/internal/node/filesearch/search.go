package filesearch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/user"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/repositories"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	patience       = 9500 * time.Millisecond
	searchPatience = 9 * time.Second
	walkPatience   = 3 * time.Second
)

var errNoList = errors.New("this computer keeps no list of its files")

func Handle(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.FileSearch
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the search is not valid")
	}
	wanted, err := wishFor(request.Query)
	if err != nil {
		return nil, err
	}
	account, err := user.Current()
	if err != nil {
		return nil, fmt.Errorf("find the account of this node: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	answers := make(chan nodelink.FoundFiles, 1)
	go func() {
		answers <- search(ctx, newCatch(wanted, account.HomeDir, repositories.Protected()), systemList())
	}()
	select {
	case answer := <-answers:
		return answer, nil
	case <-ctx.Done():
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the disk of this computer answers too slowly")
	}
}

func search(ctx context.Context, caught *catch, system list) nodelink.FoundFiles {
	searching, cancel := context.WithTimeout(ctx, searchPatience)
	defer cancel()
	source, missed := system.source, system.ask(searching, caught)
	if caught.isEmpty() && searching.Err() == nil {
		if skipped := walk(searching, caught); missed != nil || !caught.isEmpty() {
			source, missed = nodelink.SourceWalk, skipped
		}
	}
	files, complete := caught.files(ctx)
	return nodelink.FoundFiles{Files: files, Source: source, Complete: complete && missed == nil}
}
