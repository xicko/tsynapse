package explorer

import (
	"cmp"
	"errors"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/node/archives"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func isPacked(folder shelf) bool {
	_, isIn := folder.(packedShelf)
	return isIn
}

func (w *worker) archivist() archivist {
	return archivist{computer: w.computer, book: w.book, shown: w.shown}
}

func (w *worker) openPacked(item chosen) (at stop, isIn bool, err error) {
	entered, isIn, err := again(w, func() (inArchive, bool, error) { return w.archivist().enter(w.ctx, item.ExplorerSpot, false, 0) })
	if err != nil || !isIn {
		return stop{}, false, err
	}
	if !isServer(item.PlaceID) && item.isAnother(bornAt(entered.real)) {
		return stop{}, false, errMoved
	}
	name := entered.entry.Name()
	entered.inside = strings.TrimPrefix(path.Dir("/"+entered.inside), "/")
	above, _ := entered.archive.Find(entered.inside)
	entered.entry = above
	w.sources[entered.spot.PlaceID+"\n"+entered.spot.Path] = entered.size
	folder := packedShelf{inArchive: entered, folder: above, ctx: w.ctx}
	return stop{folder: folder, name: name, path: item.Path, real: folder.At(name), place: item.PlaceID}, true, nil
}

func (w *worker) inOrder() []chosen {
	places := make(map[nodelink.ExplorerSpot]int, len(w.items))
	for _, item := range w.items {
		if len(w.sources) == 0 {
			return w.items
		}
		if entered, isIn, err := w.archivist().enter(w.ctx, item.ExplorerSpot, false, 0); err == nil && isIn {
			places[item.ExplorerSpot] = entered.entry.Order()
		}
	}
	return slices.SortedStableFunc(slices.Values(w.items), func(one, other chosen) int {
		return cmp.Compare(places[one.ExplorerSpot], places[other.ExplorerSpot])
	})
}

func (w *worker) mayComeOut(into shelf) error {
	if len(w.sources) == 0 || w.job.Bytes == nil {
		return nil
	}
	var size int64
	for _, one := range w.sources {
		size += one
	}
	if folder, isHere := into.(onDisk); isHere {
		space, err := diskspace.Measure(folder.Path)
		if err == nil && *w.job.Bytes-w.job.DoneBytes > space.Free {
			return errFull
		}
	}
	if archives.Grows(*w.job.Bytes, size) {
		return archives.ErrGrows
	}
	return nil
}

func (w *worker) unpack() {
	into, err := w.openTarget()
	if err != nil {
		w.fail(w.job.To.Path, err)
		return
	}
	defer func() { _ = into.Close() }()
	if err := w.recall(into); err != nil {
		w.fail("", err)
		return
	}
	var files, bytes int64
	w.isSilent = true
	for _, item := range w.items {
		if root, isThere := w.openRoot(item); isThere {
			moreFiles, moreBytes := root.archive.Count()
			files, bytes = files+moreFiles, bytes+moreBytes
		}
	}
	w.isSilent = false
	w.change(func(told *job) { told.Files, told.Bytes, told.Problems, told.ProblemCount = &files, &bytes, nil, 0 })
	if err := w.mayComeOut(into); err != nil {
		w.fail(w.job.To.Path, err)
		return
	}
	for _, item := range w.items {
		if w.mustStop() || w.isFull {
			return
		}
		if root, isThere := w.openRoot(item); isThere {
			w.unpackInto(into, item, root)
		}
	}
	w.leaveNoHalf(into)
}

func (w *worker) openRoot(item chosen) (packedShelf, bool) {
	root, err := w.rootOf(item)
	if err != nil {
		w.fail(item.Path, err)
		return packedShelf{}, false
	}
	w.sources[item.PlaceID+"\n"+item.Path] = root.size
	return root, true
}

func (w *worker) rootOf(item chosen) (packedShelf, error) {
	if !isServer(item.PlaceID) {
		if _, _, err := w.meet(item, false); err != nil {
			return packedShelf{}, err
		}
	}
	kind := cmp.Or(archives.KindOf(path.Base(item.Path)), archives.Zip)
	at, _, err := again(w, func() (inArchive, bool, error) {
		at, err := w.archivist().read(w.ctx, item.ExplorerSpot, kind, 0)
		return at, err == nil, err
	})
	if err != nil {
		return packedShelf{}, err
	}
	at.entry, _ = at.archive.Find("")
	return packedShelf{inArchive: at, folder: at.entry, ctx: w.ctx}, nil
}

func (w *worker) unpackInto(into shelf, item chosen, root packedShelf) {
	as, err := w.folderFor(into, item, root)
	if err != nil {
		w.fail(item.Path, err)
		return
	}
	folder, err := enterTarget(into, as)
	if err != nil {
		w.fail(item.Path, err)
		return
	}
	defer func() { _ = folder.Close() }()
	for _, one := range root.archive.LeftOut() {
		w.fail(path.Join(item.Path, nodelink.ShownExplorerName(one.Name)), one.Why)
	}
	isWhole := len(root.archive.LeftOut()) == 0
	for _, one := range root.folder.Children() {
		if w.mustStop() || w.isFull {
			return
		}
		name := one.Name()
		at := stop{folder: root, name: name, path: path.Join(item.Path, nodelink.ShownExplorerName(name)), real: root.At(name), place: item.PlaceID, depth: 1}
		if !w.bring(load{stop: at, into: folder, inside: thereBoth}) {
			isWhole = false
		}
	}
	if !isWhole {
		_ = into.Remove(as, true)
	}
}

func (w *worker) folderFor(into shelf, item chosen, root packedShelf) (as string, err error) {
	key := item.PlaceID + "\n" + item.Path
	if known, isKnown := w.done[key]; isKnown {
		if _, err := into.Lstat(filepath.Base(known.To)); !errors.Is(err, fs.ErrNotExist) {
			return filepath.Base(known.To), err
		}
	}
	name, isPath := nodelink.ExplorerPathOnDisk(path.Base(item.Path))
	if !isPath {
		return "", errBadName
	}
	name = archives.WithoutEnding(name)
	if isNameOfOurs(name) {
		return "", errOurName
	}
	as = name
	for range mostClaims {
		_, taken := into.Lstat(as)
		if taken == nil {
			as, err = w.freeName(load{stop: stop{name: name}, details: root.folder, into: into})
		} else if !errors.Is(taken, fs.ErrNotExist) {
			err = taken
		}
		if err != nil {
			return "", err
		}
		if err = makeTop(into, as); !errors.Is(err, fs.ErrExist) {
			break
		}
	}
	if err != nil {
		return "", asNewName(err)
	}
	_, isHere := into.(onDisk)
	w.remember(step{Kind: stepMade, Key: key, Path: item.Path, To: into.At(as), IsFolder: true, IsFinal: !isHere})
	return as, nil
}

func makeTop(into shelf, name string) error {
	if here, isHere := into.(onDisk); isHere {
		return here.Root.Mkdir(name, newFolderMode)
	}
	return into.Mkdir(name)
}

func again[Answer any](w *worker, ask func() (Answer, bool, error)) (Answer, bool, error) {
	for {
		answer, isIn, err := ask()
		if err == nil {
			w.isBack()
		}
		if !w.awaits(err) {
			return answer, isIn, err
		}
	}
}
