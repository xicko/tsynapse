package filesearch

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const readAtOnce = 500

var errNotAll = errors.New("not every folder was looked at")

func walk(ctx context.Context, caught *catch) error {
	ctx, cancel := context.WithTimeout(ctx, walkPatience)
	defer cancel()
	var skipped error
	folders, hidden := []string{filepath.Clean(caught.home)}, []string{}
	for len(folders)+len(hidden) > 0 {
		if len(folders) == 0 {
			folders, hidden = hidden, nil
		}
		folder := folders[0]
		folders = folders[1:]
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if slices.Contains(caught.asks, folder) {
			skipped = errNotAll
			continue
		}
		err := entriesOf(ctx, folder, func(entry os.DirEntry) {
			path := filepath.Join(folder, entry.Name())
			caught.take(path)
			switch {
			case !entry.IsDir() || isUninteresting(path):
			case strings.HasPrefix(entry.Name(), "."):
				hidden = append(hidden, path)
			default:
				folders = append(folders, path)
			}
		})
		if err != nil {
			skipped = errNotAll
		}
	}
	return skipped
}

func entriesOf(ctx context.Context, folder string, each func(entry os.DirEntry)) error {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	opened, err := root.Open(".")
	if err != nil {
		return err
	}
	defer func() { _ = opened.Close() }()
	for ctx.Err() == nil {
		entries, err := opened.ReadDir(readAtOnce)
		for _, entry := range entries {
			each(entry)
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
	return ctx.Err()
}
