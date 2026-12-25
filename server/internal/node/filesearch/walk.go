package filesearch

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"golang.org/x/sync/errgroup"
)

const (
	readAtOnce    = 500
	readersAtOnce = 4
	filesOfMacOS  = "Library"
)

var errNotAll = errors.New("not every folder was looked at")

type walker struct {
	caught *catch

	mutex   sync.Mutex
	next    []string
	late    []string
	skipped error
}

func walk(ctx context.Context, caught *catch) error {
	ctx, cancel := context.WithTimeout(ctx, walkPatience)
	defer cancel()
	walking := &walker{caught: caught}
	level := []string{filepath.Clean(caught.home)}
	for len(level) > 0 && ctx.Err() == nil {
		var readers errgroup.Group
		readers.SetLimit(readersAtOnce)
		for _, folder := range level {
			readers.Go(func() error {
				walking.read(ctx, folder)
				return nil
			})
		}
		_ = readers.Wait()
		level, walking.next = walking.next, nil
		if len(level) == 0 {
			level, walking.late = walking.late, nil
		}
	}
	return errors.Join(ctx.Err(), walking.skipped)
}

func (w *walker) read(ctx context.Context, folder string) {
	err := errNotAll
	if !slices.Contains(w.caught.asks, folder) {
		err = entriesOf(ctx, folder, func(entries []os.DirEntry) { w.take(folder, entries) })
	}
	if err != nil {
		w.mutex.Lock()
		defer w.mutex.Unlock()
		w.skipped = errNotAll
	}
}

func (w *walker) take(folder string, entries []os.DirEntry) {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	for _, entry := range entries {
		path := filepath.Join(folder, entry.Name())
		w.caught.take(path)
		switch {
		case !entry.IsDir() || isUninteresting(path):
		case strings.HasPrefix(entry.Name(), "."), entry.Name() == filesOfMacOS:
			w.late = append(w.late, path)
		default:
			w.next = append(w.next, path)
		}
	}
}

func entriesOf(ctx context.Context, folder string, each func(entries []os.DirEntry)) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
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
		each(entries)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
	return ctx.Err()
}
