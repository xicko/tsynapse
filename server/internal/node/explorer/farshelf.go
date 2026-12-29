package explorer

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	mostTries  = 3
	untilRetry = 2 * time.Second
)

type line struct {
	ctx  context.Context
	book *book
	spot nodelink.ExplorerSpot
}

func (w *worker) lineTo(placeID string) line {
	return line{ctx: w.ctx, book: w.book, spot: nodelink.ExplorerSpot{PlaceID: placeID, Path: w.job.ID}}
}

func isCut(err error) bool {
	return nodelink.HasCode(err, nodelink.CodeExplorerUnreachable)
}

func askAgain[Answer any](l line, do func(far remote, hasTried bool) (Answer, error)) (Answer, error) {
	type given struct {
		answer Answer
		err    error
	}
	for tries := 1; ; tries++ {
		told, err := onServer(l.ctx, l.book, l.spot, func(far remote) (given, error) {
			answer, err := do(far, tries > 1)
			if stateOf(err) != "" {
				return given{}, err
			}
			return given{answer: answer, err: err}, nil
		})
		if err == nil {
			return told.answer, told.err
		}
		if !isCut(err) || tries == mostTries {
			return told.answer, err
		}
		select {
		case <-l.ctx.Done():
			return told.answer, err
		case <-time.After(untilRetry):
		}
	}
}

type farShelf struct {
	line

	folder string
	seen   map[string]fs.FileInfo
}

func (w *worker) openFar(item chosen, goesAway bool) (at farShelf, name string, err error) {
	at.line = w.lineTo(item.PlaceID)
	real, err := askAgain(at.line, func(far remote, _ bool) (string, error) {
		full, err := far.locate(item.ExplorerSpot)
		if err != nil {
			return "", err
		}
		real, err := far.reach(full)
		if err == nil && goesAway && far.mayHold(real, w.kept) {
			err = errHoldsOurs
		}
		return real, err
	})
	at.folder = path.Dir(real)
	return at, path.Base(real), err
}

func (f farShelf) At(name string) string { return path.Join(f.folder, name) }

func (f farShelf) Lstat(name string) (fs.FileInfo, error) {
	if known, isKnown := f.seen[name]; isKnown {
		delete(f.seen, name)
		return known, nil
	}
	return askAgain(f.line, func(far remote, _ bool) (fs.FileInfo, error) {
		if !far.canSay(name) {
			return nil, errBadName
		}
		return far.Look(f.At(name))
	})
}

func (f farShelf) Names() ([]string, error) {
	return askAgain(f.line, func(far remote, _ bool) ([]string, error) {
		found, err := far.List(far.ctx, f.folder)
		if err != nil {
			return nil, err
		}
		names := make([]string, 0, len(found))
		for _, one := range found {
			name := one.Name()
			if name == "" || name == "." || name == ".." || strings.Contains(name, "/") {
				continue
			}
			names = append(names, name)
			if far.canSay(name) {
				f.seen[name] = one
			}
		}
		return names, nil
	})
}

func (f farShelf) Enter(name string, _ fs.FileInfo) (shelf, error) {
	inside := farShelf{line: f.line, folder: f.At(name), seen: map[string]fs.FileInfo{}}
	_, err := askAgain(f.line, func(far remote, _ bool) (struct{}, error) {
		now, err := far.Look(inside.folder)
		switch {
		case err != nil:
		case !now.IsDir():
			err = errMoved
		case holdsSettings(func(name string) (fs.FileInfo, error) { return far.Look(path.Join(inside.folder, name)) }):
			err = errOwnFolder
		}
		return struct{}{}, err
	})
	if err != nil {
		return nil, err
	}
	return inside, nil
}

func (farShelf) IsMounted() bool { return false }

func (f farShelf) Remove(name string, isFolder bool) error {
	_, err := askAgain(f.line, func(far remote, hasTried bool) (struct{}, error) {
		err := far.Remove(f.At(name), isFolder)
		if hasTried && errors.Is(err, fs.ErrNotExist) {
			err = nil
		}
		if err != nil && isFolder && stateOf(err) == "" {
			if left, problem := far.List(far.ctx, f.At(name)); problem == nil && len(left) > 0 {
				err = errNotEmpty
			}
		}
		return struct{}{}, err
	})
	return err
}

func (farShelf) Close() error { return nil }
