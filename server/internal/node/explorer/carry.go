package explorer

import (
	"cmp"
	"context"
	"crypto/rand"
	"errors"
	"io/fs"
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
	into    shelf
	inside  string
	as      string
}

func (l load) wanted() string {
	return cmp.Or(l.as, l.name)
}

func (w *worker) carry() {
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
	w.countFirst()
	if err := w.mayComeOut(into); err != nil {
		w.fail(w.job.To.Path, err)
		return
	}
	for _, item := range w.inOrder() {
		if w.mustStop() || w.isFull {
			return
		}
		w.carryItem(item, into)
	}
	w.leaveNoHalf(into)
}

func (w *worker) openTarget() (shelf, error) {
	if w.job.Host != nil {
		return w.openElsewhere(*w.job.Host)
	}
	if isServer(w.job.To.PlaceID) {
		return w.openFarTarget(*w.job.To)
	}
	return w.openDiskTarget()
}

func (w *worker) openDiskTarget() (onDisk, error) {
	real, err := w.target(w.ctx, *w.job.To)
	if err != nil {
		return onDisk{}, err
	}
	return w.openDisk(real)
}

func (c computer) target(ctx context.Context, to nodelink.ExplorerSpot) (string, error) {
	at, full, err := c.locate(ctx, to)
	if err != nil {
		return "", err
	}
	real, err := c.follow(at, full)
	if err == nil && !c.isFolder(real) {
		err = errNoFolder
	}
	return real, err
}

func (w *worker) carryItem(item chosen, into shelf) {
	at, isThere := w.open(item, w.moves())
	if !isThere {
		return
	}
	defer func() { _ = at.folder.Close() }()
	isInside, err := w.isInside(at, into)
	if err == nil && isInside {
		err = errIntoItself
	}
	if err != nil {
		w.fail(item.Path, err)
		return
	}
	w.bring(load{stop: at, into: into, as: item.As})
}

func (w *worker) moves() bool {
	return w.job.Kind == jobMove
}

func (w *worker) bring(one load) (isWhole bool) {
	if w.mustStop() || w.isFull {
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
	if isNameOfOurs(one.wanted()) {
		return "", false, errOurName
	}
	if _, isHere := one.into.(onDisk); isHere && !isPossibleHere(one.wanted()) {
		return "", false, errBadName
	}
	there, err := one.into.Lstat(one.wanted())
	if errors.Is(err, fs.ErrNotExist) {
		return one.wanted(), false, nil
	}
	if err != nil {
		return "", false, err
	}
	if one.isAlreadyThere(there) {
		if w.moves() {
			w.skip(*one)
			return "", false, nil
		}
		as, err = w.freeName(*one)
		return as, false, err
	}
	if w.isAgain && w.job.Part == one.into.At(w.partName()) && !one.details.IsDir() && isSameContent(one.details, there) {
		w.skip(*one)
		return "", false, nil
	}
	choice := one.inside
	if choice == "" {
		choice, there, err = w.decide(*one, there)
	}
	if choice != "" && errors.Is(err, fs.ErrNotExist) {
		return one.wanted(), false, nil
	}
	if err != nil {
		return "", false, err
	}
	if choice == thereReplace && w.hasBrought(one.into, one.wanted(), there) {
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
		return one.wanted(), true, nil
	case thereSkip:
		w.skip(*one)
	}
	return "", false, nil
}

func (w *worker) decide(one load, there fs.FileInfo) (choice string, now fs.FileInfo, err error) {
	for {
		choice = w.choose(one, there)
		now, err = one.into.Lstat(one.wanted())
		if choice == "" || err != nil || one.into.IsSame(now, there) && (now.IsDir() || isSameContent(now, there)) {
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

func (w *worker) hasBrought(into shelf, name string, there fs.FileInfo) bool {
	brought, isKnown := w.brought[strings.ToLower(into.At(name))]
	if !isKnown {
		return false
	}
	details, err := into.LstatAt(brought)
	return err == nil && into.IsSame(details, there)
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
		name := numbered(one.wanted(), number)
		if _, err := one.into.Lstat(name); errors.Is(err, fs.ErrNotExist) {
			return name, nil
		} else if err != nil {
			return "", err
		}
	}
	return filename.Labelled(one.wanted(), rand.Text()), nil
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
	if details, err := at.folder.Lstat("."); err == nil {
		at.disk = diskOf(details)
	}
	w.visit(at, errand{staysOnADisk: true, file: func(_ stop, details fs.FileInfo) error {
		files++
		bytes += sizeOnDisk(details)
		return nil
	}})
	w.isSilent = before
	return files, bytes, w.obstacle == nil && w.ctx.Err() == nil
}

func (w *worker) moveWhole(one load, as string, replaces bool) (isMoved bool, err error) {
	from, into, areDisks := one.disks()
	_, server, isOneServer := one.onOneServer()
	if !areDisks && !isOneServer {
		return false, nil
	}
	files, bytes, isFree := w.scan(one.stop)
	if !isFree {
		return false, nil
	}
	switch {
	case isOneServer:
		if replaces {
			err = w.announceReplaced(server, as)
		}
		if err == nil {
			err = server.take(one.real, as, replaces)
		}
	case replaces:
		err = freename.Replace(from.Folder, one.name, into.Folder, as)
	default:
		err = freename.Move(from.Folder, one.name, into.Folder, as)
	}
	if freename.IsOtherDisk(err) || isOneServer && mayWorkByCopying(err) {
		w.apart[one.shelf()] = true
		return false, nil
	}
	if err != nil {
		return false, asNewName(err)
	}
	w.remember(step{Kind: stepMoved, IsFinal: replaces || isOneServer, Key: one.key(), Path: one.path, From: one.real, To: one.into.At(as), Files: files, Bytes: bytes})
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
	if w.moves() && inside.IsMounted() {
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
	if err := one.folder.Remove(one.name, true); err != nil {
		w.fail(one.path, err)
		return false
	}
	w.remember(step{Kind: stepLeft, IsFinal: !w.canUndo(one), Path: one.path, From: one.real, Mode: one.details.Mode().Perm()})
	return true
}

func mayWorkByCopying(err error) bool {
	return err != nil && stateOf(err) == "" && !errors.Is(err, fs.ErrExist) && !errors.Is(err, fs.ErrNotExist)
}

func (w *worker) syncTarget(one load) error {
	if into, isHere := one.into.(onDisk); isHere && w.moves() {
		return syncFolder(into.Root)
	}
	return nil
}

func (s stop) shelf() string {
	return s.place + strconv.FormatUint(s.disk, 10)
}

func enterTarget(folder shelf, name string) (shelf, error) {
	details, err := folder.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !details.IsDir() {
		return nil, errMoved
	}
	return folder.Enter(name, details)
}

func (w *worker) bringInside(one load, inside shelf, as string, isNew bool) (isWhole bool, err error) {
	if isNew {
		if err := one.into.Mkdir(as); err != nil {
			return false, asNewName(err)
		}
		if err := w.syncTarget(one); err != nil {
			return false, err
		}
	}
	if _, isKnown := w.done[one.key()]; !isKnown {
		kind := stepEntered
		if isNew {
			kind = stepMade
		}
		w.remember(step{Kind: kind, Key: one.key(), Path: one.path, To: one.into.At(as), IsFolder: true, IsFinal: !w.canUndo(one)})
	}
	into, err := enterTarget(one.into, as)
	if err != nil {
		return false, err
	}
	defer func() { _ = into.Close() }()
	next := load{into: into, inside: one.inside, stop: stop{folder: inside, place: one.place, disk: diskOf(one.details), depth: one.depth + 1}}
	source, target, areDisks := next.disks()
	if isNew && areDisks {
		if err := passRulesOn(source.Root, target.Root); err != nil {
			return false, err
		}
	}
	names, err := inside.Names()
	if err != nil {
		return false, err
	}
	isWhole = true
	for _, name := range names {
		next.name, next.path, next.real = name, path.Join(one.path, nodelink.ShownExplorerName(name)), inside.At(name)
		if !w.bring(next) {
			isWhole = false
		}
	}
	if made := w.done[one.key()]; isNew || made.Kind == stepMade {
		if !areDisks {
			one.into.Dress(as, modeOf(one.details), timeOf(one.details))
			return isWhole, nil
		}
		err = w.finishFolder(one, source.Root, target, as)
	}
	return isWhole, err
}
