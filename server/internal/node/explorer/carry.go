package explorer

import (
	"crypto/rand"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/xicko/tsynapse/server/internal/filename"
	"github.com/xicko/tsynapse/server/internal/node/freename"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	thereAsk     = "ask"
	thereSkip    = "skip"
	thereReplace = "replace"
	thereBoth    = "both"

	mostCopies = 100
)

type load struct {
	stop

	details fs.FileInfo
	into    freename.Folder
	inside  string
}

func (w *worker) carry() {
	into, err := w.openTarget()
	if err != nil {
		w.fail(w.job.To.Path, err)
		return
	}
	defer func() { _ = into.Close() }()
	if err := w.recall(); err != nil {
		w.fail("", err)
		return
	}
	w.countFirst()
	for _, item := range w.job.items {
		if w.ctx.Err() != nil || w.isFull {
			return
		}
		w.carryItem(item, into)
	}
}

func (w *worker) openTarget() (freename.Folder, error) {
	at, full, err := w.locate(w.ctx, *w.job.To)
	if err != nil {
		return freename.Folder{}, err
	}
	real, err := w.follow(at, full)
	if err != nil {
		return freename.Folder{}, err
	}
	if !w.isFolder(real) {
		return freename.Folder{}, errNoFolder
	}
	return freename.Open(real)
}

func (w *worker) carryItem(item nodelink.ExplorerSpot, into freename.Folder) {
	real, isThere := w.find(item, w.moves())
	if !isThere {
		return
	}
	if holds(real, []string{into.Path}) {
		w.fail(item.Path, errIntoItself)
		return
	}
	folder, err := os.OpenRoot(filepath.Dir(real))
	if err != nil {
		w.fail(item.Path, err)
		return
	}
	defer func() { _ = folder.Close() }()
	around, err := folder.Stat(".")
	if err != nil {
		w.fail(item.Path, err)
		return
	}
	w.bring(load{stop: stop{folder: folder, name: filepath.Base(real), path: item.Path, real: real, place: item.PlaceID, disk: diskOf(around)}, into: into})
}

func (w *worker) moves() bool {
	return w.job.Kind == jobMove
}

func (w *worker) bring(one load) (isWhole bool) {
	if w.ctx.Err() != nil || w.isFull {
		return false
	}
	known, isKnown := w.done[one.key()]
	if isKnown && !known.IsFolder {
		return w.leaveSource(one, known)
	}
	var err error
	one.details, err = one.folder.Lstat(one.name)
	if err == nil && isOurs(one.name) {
		err = errOwnFolder
	}
	if err != nil {
		w.fail(one.path, err)
		return false
	}
	if isKnown {
		return w.bringFolder(one, filepath.Base(known.To), false)
	}
	as, replaces, err := w.nameThere(&one)
	if err != nil {
		w.fail(one.path, err)
		return false
	}
	if as == "" {
		return false
	}
	if w.moves() && !w.apart[one.shelf()] && (!replaces || !one.details.IsDir()) {
		isMoved, err := w.moveWhole(one, as, replaces)
		if err != nil {
			w.fail(one.path, err)
		}
		if isMoved || err != nil {
			return isMoved
		}
	}
	if one.details.IsDir() {
		return w.bringFolder(one, as, !replaces)
	}
	if err := w.bringFile(one, as, replaces); err != nil {
		w.fail(one.path, err)
		return false
	}
	return true
}

func (w *worker) nameThere(one *load) (as string, replaces bool, err error) {
	if isNameOfOurs(one.name) {
		return "", false, errOurName
	}
	there, err := one.into.Root.Lstat(one.name)
	if errors.Is(err, fs.ErrNotExist) {
		return one.name, false, nil
	}
	if err != nil {
		return "", false, err
	}
	if os.SameFile(there, one.details) {
		if w.moves() {
			w.skip(*one)
			return "", false, nil
		}
		as, err = w.freeName(*one)
		return as, false, err
	}
	if w.isAgain && filepath.Dir(w.job.Part) == one.into.Path && !one.details.IsDir() && isSameContent(one.details, there) {
		w.skip(*one)
		return "", false, nil
	}
	choice := one.inside
	if choice == "" {
		choice, there, err = w.decide(*one, there)
	}
	if choice != "" && errors.Is(err, fs.ErrNotExist) {
		return one.name, false, nil
	}
	if err != nil {
		return "", false, err
	}
	if choice == thereReplace && w.hasBrought(one.into, one.name, there) {
		choice = thereBoth
	}
	switch choice {
	case thereBoth:
		as, err = w.freeName(*one)
		return as, false, err
	case thereReplace:
		if there.IsDir() != one.details.IsDir() {
			return "", false, errOtherKind
		}
		one.inside = thereReplace
		return one.name, true, nil
	case thereSkip:
		w.skip(*one)
	}
	return "", false, nil
}

func (w *worker) decide(one load, there fs.FileInfo) (choice string, now fs.FileInfo, err error) {
	for {
		choice = w.choose(one, there)
		now, err = one.into.Root.Lstat(one.name)
		if choice == "" || err != nil || os.SameFile(now, there) && (now.IsDir() || isSameContent(now, there)) {
			return choice, now, err
		}
		there = now
	}
}

func (w *worker) noteBrought(done step) {
	if done.Kind == stepCopied || done.Kind == stepMoved {
		w.brought[strings.ToLower(done.To)] = done.To
	}
}

func (w *worker) hasBrought(into freename.Folder, name string, there fs.FileInfo) bool {
	brought, isKnown := w.brought[strings.ToLower(filepath.Join(into.Path, name))]
	if !isKnown {
		return false
	}
	details, err := os.Lstat(brought)
	return err == nil && os.SameFile(details, there)
}

func isSameContent(one, other fs.FileInfo) bool {
	return one.Mode().Type() == other.Mode().Type() && one.Size() == other.Size() && one.ModTime().Equal(other.ModTime())
}

func (w *worker) freeName(one load) (string, error) {
	numbered := filename.Numbered
	if one.details.IsDir() {
		numbered = filename.NumberedFolder
	}
	for number := 2; number <= mostCopies; number++ {
		name := numbered(one.name, number)
		if _, err := one.into.Root.Lstat(name); errors.Is(err, fs.ErrNotExist) {
			return name, nil
		} else if err != nil {
			return "", err
		}
	}
	return filename.Labelled(one.name, rand.Text()), nil
}

func (w *worker) skip(one load) {
	files, bytes, _ := w.scan(one.stop)
	w.change(func(told *job) {
		if told.Files != nil && told.Bytes != nil {
			files, bytes = *told.Files-files, *told.Bytes-bytes
			told.Files, told.Bytes = &files, &bytes
		}
	})
}

func (w *worker) scan(at stop) (files, bytes int64, isFree bool) {
	before := w.isSilent
	w.isSilent, w.obstacle = true, nil
	at.disk = 0
	if details, err := at.folder.Stat("."); err == nil {
		at.disk = diskOf(details)
	}
	w.visit(at, errand{staysOnADisk: true, file: func(_ *os.Root, _ string, details fs.FileInfo) error {
		files++
		bytes += sizeOnDisk(details)
		return nil
	}})
	w.isSilent = before
	return files, bytes, w.obstacle == nil && w.ctx.Err() == nil
}

func (w *worker) moveWhole(one load, as string, replaces bool) (isMoved bool, err error) {
	files, bytes, isFree := w.scan(one.stop)
	if !isFree {
		return false, nil
	}
	rename := freename.Move
	if replaces {
		rename = freename.Replace
	}
	err = rename(freename.Folder{Root: one.folder, Path: filepath.Dir(one.real)}, one.name, one.into, as)
	if freename.IsOtherDisk(err) {
		w.apart[one.shelf()] = true
		return false, nil
	}
	if err != nil {
		return false, asNewName(err)
	}
	w.remember(step{Kind: stepMoved, IsFinal: replaces, Key: one.key(), Path: one.path, From: one.real, To: filepath.Join(one.into.Path, as), Files: files, Bytes: bytes})
	w.did(as, files, bytes)
	return true, nil
}

func (w *worker) bringFolder(one load, as string, isNew bool) (isWhole bool) {
	if w.moves() && diskOf(one.details) != one.disk {
		w.fail(one.path, errOtherDisk)
		return false
	}
	inside, err := w.enter(one.stop, one.details)
	if err != nil {
		w.fail(one.path, err)
		return false
	}
	if w.moves() && isMounted(inside) {
		err = errOtherDisk
	} else {
		isWhole, err = w.bringInside(one, inside, as, isNew)
	}
	if err := errors.Join(err, inside.Close()); err != nil {
		w.fail(one.path, err)
		return false
	}
	if !isWhole || !w.moves() {
		return isWhole
	}
	if err := one.folder.Remove(one.name); err != nil {
		w.fail(one.path, err)
		return false
	}
	w.remember(step{Kind: stepLeft, Path: one.path, From: one.real, Mode: one.details.Mode().Perm()})
	return true
}

func (s stop) shelf() string {
	return s.place + strconv.FormatUint(s.disk, 10)
}

func (w *worker) enterTarget(folder *os.Root, name, real string) (*os.Root, error) {
	details, err := folder.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !details.IsDir() {
		return nil, errMoved
	}
	return w.enter(stop{folder: folder, name: name, real: real}, details)
}

func (w *worker) bringInside(one load, inside *os.Root, as string, isNew bool) (isWhole bool, err error) {
	real := filepath.Join(one.into.Path, as)
	if isNew {
		if err := one.into.Root.Mkdir(as, storeMode); err != nil {
			return false, asNewName(err)
		}
		if w.moves() {
			if err := syncFolder(one.into.Root); err != nil {
				return false, err
			}
		}
	}
	if _, isKnown := w.done[one.key()]; !isKnown {
		kind := stepEntered
		if isNew {
			kind = stepMade
		}
		w.remember(step{Kind: kind, Key: one.key(), Path: one.path, To: real, IsFolder: true})
	}
	root, err := w.enterTarget(one.into.Root, as, real)
	if err != nil {
		return false, err
	}
	into := freename.Folder{Root: root, Path: real}
	defer func() { _ = into.Close() }()
	names, err := namesIn(inside)
	if err != nil {
		return false, err
	}
	isWhole = true
	for _, name := range names {
		next := load{into: into, inside: one.inside, stop: stop{
			folder: inside, name: name, path: path.Join(one.path, nodelink.ShownExplorerName(name)), real: filepath.Join(one.real, name), place: one.place, disk: diskOf(one.details), depth: one.depth + 1,
		}}
		if !w.bring(next) {
			isWhole = false
		}
	}
	if made := w.done[one.key()]; isNew || made.Kind == stepMade {
		_ = one.into.Root.Chmod(as, one.details.Mode().Perm())
		_ = one.into.Root.Chtimes(as, one.details.ModTime(), one.details.ModTime())
	}
	return isWhole, nil
}
