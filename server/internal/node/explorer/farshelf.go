package explorer

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/servers"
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
			err = saidThere(err)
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
	isUnix bool
	seen   map[string]fs.FileInfo
}

type farSpot struct {
	real   string
	isUnix bool
}

func (w *worker) openFar(item chosen, goesAway bool) (at farShelf, name string, err error) {
	at.line = w.lineTo(item.PlaceID)
	spot, err := askAgain(at.line, func(far remote, _ bool) (farSpot, error) {
		full, err := far.locate(item.ExplorerSpot)
		if err != nil {
			return farSpot{}, err
		}
		real, err := far.reach(full)
		if err == nil && goesAway && far.mayHold(real, w.kept) {
			err = errHoldsOurs
		}
		return farSpot{real: real, isUnix: far.System() == servers.Unix}, err
	})
	at.folder, at.isUnix = path.Dir(spot.real), spot.isUnix
	return at, path.Base(spot.real), err
}

func (w *worker) openFarTarget(to nodelink.ExplorerSpot) (farShelf, error) {
	at := farShelf{line: w.lineTo(to.PlaceID)}
	spot, err := askAgain(at.line, func(far remote, _ bool) (farSpot, error) {
		return far.folderAt(to)
	})
	at.folder, at.isUnix = spot.real, spot.isUnix
	return at, err
}

func (r remote) folderAt(to nodelink.ExplorerSpot) (farSpot, error) {
	full, err := r.locate(to)
	if err != nil {
		return farSpot{}, err
	}
	real, err := r.follow(full)
	if err != nil {
		return farSpot{}, err
	}
	details, err := r.Follow(real)
	if err == nil && !details.IsDir() {
		err = errNoFolder
	}
	return farSpot{real: real, isUnix: r.System() == servers.Unix}, err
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

func (f farShelf) LstatAt(full string) (fs.FileInfo, error) {
	return askAgain(f.line, func(far remote, _ bool) (fs.FileInfo, error) { return far.Look(full) })
}

func (f farShelf) IsSame(one, other fs.FileInfo) bool {
	return one.Mode().Type() == other.Mode().Type() && (one.IsDir() || isSameContent(one, other))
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
	inside := farShelf{line: f.line, folder: f.At(name), isUnix: f.isUnix, seen: map[string]fs.FileInfo{}}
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

func (f farShelf) Remove(name string, isFolder bool) error { return f.remove(f.At(name), isFolder) }

func (f farShelf) RemoveAt(full string) error { return f.remove(full, false) }

func (f farShelf) remove(full string, isFolder bool) error {
	return f.change(func(far remote, hasTried bool) error {
		err := far.Remove(full, isFolder)
		if hasTried && errors.Is(err, fs.ErrNotExist) {
			err = nil
		}
		if err != nil && isFolder && stateOf(err) == "" {
			if left, problem := far.List(far.ctx, full); problem == nil && len(left) > 0 {
				err = errNotEmpty
			}
		}
		return err
	})
}

func (f farShelf) change(do func(far remote, hasTried bool) error) error {
	_, err := askAgain(f.line, func(far remote, hasTried bool) (struct{}, error) { return struct{}{}, do(far, hasTried) })
	return err
}

func (f farShelf) Mkdir(name string) error {
	return f.change(func(far remote, _ bool) error { return far.MakeFolder(f.At(name)) })
}

func (f farShelf) Dress(name string, mode fs.FileMode, changed time.Time) {
	_ = f.change(func(far remote, _ bool) error { return far.Dress(f.At(name), mode, changed) })
}

func (f farShelf) Settle(part, as string, replaces bool) error {
	return f.take(f.At(part), as, replaces)
}

func (f farShelf) aside() string { return f.At(partStart + f.spot.Path + asideEnd) }

func (r remote) putBack(aside, as string) error {
	if _, err := r.Look(aside); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	if _, err := r.Look(as); errors.Is(err, fs.ErrNotExist) {
		return r.Rename(aside, as)
	} else if err != nil {
		return err
	}
	return r.Remove(aside, false)
}

func (f farShelf) take(from, as string, replaces bool) error {
	return f.change(func(far remote, hasTried bool) error {
		if hasTried {
			if err := far.putBack(f.aside(), f.At(as)); err != nil {
				return err
			}
			_, isGone := far.Look(from)
			if _, err := far.Look(f.At(as)); err == nil && errors.Is(isGone, fs.ErrNotExist) {
				return nil
			}
		}
		if replaces {
			return far.Replace(from, f.At(as), f.aside())
		}
		if _, err := far.Look(f.At(as)); err == nil {
			return fs.ErrExist
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return far.Rename(from, f.At(as))
	})
}

func (farShelf) Close() error { return nil }

func (w *worker) waits(patience time.Duration) bool {
	select {
	case <-w.ctx.Done():
		return false
	case <-time.After(patience):
		return true
	}
}
