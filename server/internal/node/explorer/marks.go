package explorer

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const twinStart = "._"

var (
	errNoFork  = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "this disk cannot keep the resource fork of this file, so it was left where it is")
	errCutFork = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "it arrived without its resource fork, which this disk cannot keep")
	errNoMarks = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "it arrived without some of its tags and other marks, which this disk cannot keep")
	errNoRules = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "it arrived without its access rules, which this disk cannot keep")
)

func (w *worker) tellLost(path string, lost error) {
	for _, one := range []error{errCutFork, errNoMarks, errNoRules} {
		if errors.Is(lost, one) {
			w.fail(path, one)
		}
	}
}

func (w *worker) finishFile(one load, part, as string, replaces bool) (lost, err error) {
	from, to, err := openBoth(one.from.Root, one.name, one.into.Root, as)
	if err != nil {
		return nil, err
	}
	defer func() { _, _ = from.Close(), to.Close() }()
	if lost = missingMarks(from, to); lost != nil {
		if err := removed(one.into.Root, twinStart+part); err != nil {
			return nil, err
		}
	}
	if errors.Is(lost, errNoFork) {
		switch {
		case !w.moves():
			lost = errors.Join(lost, errCutFork)
		case replaces:
			return nil, errNoFork
		default:
			return nil, errors.Join(errNoFork, removed(one.into.Root, as))
		}
	}
	return errors.Join(lost, keepRules(from, to)), nil
}

func (w *worker) finishFolder(one load, inside, made *os.Root, as string) error {
	from, to, err := openBoth(inside, ".", made, ".")
	if err != nil {
		return err
	}
	defer func() { _, _ = from.Close(), to.Close() }()
	lost := keepMarks(from, to)
	if isFull(lost) {
		return lost
	}
	_ = one.into.Root.Chmod(as, one.details.Mode().Perm())
	_ = one.into.Root.Chtimes(as, one.details.ModTime(), one.details.ModTime())
	w.tellLost(one.path, errors.Join(lost, keepRules(from, to)))
	return nil
}

func passRulesOn(inside, made *os.Root) error {
	from, to, err := openBoth(inside, ".", made, ".")
	if err != nil {
		return err
	}
	defer func() { _, _ = from.Close(), to.Close() }()
	if !forbids(from) {
		_ = keepRules(from, to)
	}
	return nil
}

func openBoth(folder *os.Root, name string, into *os.Root, as string) (from, to *os.File, err error) {
	if from, err = folder.Open(name); err != nil {
		return nil, nil, err
	}
	if to, err = into.Open(as); err != nil {
		return nil, nil, errors.Join(err, from.Close())
	}
	return from, to, nil
}

func (w *worker) withoutTwinItems() []chosen {
	all := make(map[nodelink.ExplorerSpot]bool, len(w.job.items))
	for _, item := range w.job.items {
		all[item.ExplorerSpot] = true
	}
	return slices.DeleteFunc(slices.Clone(w.job.items), func(item chosen) bool {
		folder, name := path.Split(item.Path)
		owner, isApart := strings.CutPrefix(name, twinStart)
		return isApart && all[nodelink.ExplorerSpot{PlaceID: item.PlaceID, Path: folder + owner}] && w.isTwinItem(item, owner)
	})
}

func (w *worker) isTwinItem(item chosen, owner string) bool {
	real, _, err := w.meet(item, false)
	if err != nil {
		return false
	}
	folder, err := os.OpenRoot(filepath.Dir(real))
	if err != nil {
		return false
	}
	defer func() { _ = folder.Close() }()
	opened, err := folder.Open(".")
	if err != nil {
		return false
	}
	defer func() { _ = opened.Close() }()
	return len(withoutTwins(folder, opened, []string{owner, filepath.Base(real)})) == 1
}
