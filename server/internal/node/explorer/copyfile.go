package explorer

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/archives"
)

const (
	partStart  = ".tsynapse-"
	partEnd    = ".part"
	asideEnd   = ".old"
	probeEnd   = "-look.part"
	copyBuffer = 1 << 20
	partMode   = 0o600

	mostTries = 3

	cleaningPatience = 10 * time.Second
)

func (w *worker) bringFile(one load, as string, replaces bool) (err error) {
	part := w.partName()
	_, _, areDisks := one.disks()
	if !w.isHalf(one) {
		if err := w.dropHalf(one.into); err != nil {
			return err
		}
	}
	if err := w.announcePart(one.into.At(part)); err != nil {
		return err
	}
	defer func() {
		if err != nil && !w.keepsHalf(err) {
			err = errors.Join(err, w.cleanUp(one.into, part))
		}
		if w.job.Half != nil && !w.keepsHalf(err) {
			err = errors.Join(err, w.keepHalf(nil))
		}
	}()
	var lost error
	switch mode := one.details.Mode(); {
	case !mode.IsRegular() && mode.Type() != fs.ModeSymlink:
		return errNoFile
	case !mode.IsRegular() && isPacked(one.folder):
		return archives.ErrLink
	case !areDisks && !mode.IsRegular():
		return errNoLink
	case !areDisks:
		lost, err = w.bringAcross(one, part)
	case mode.IsRegular():
		err = w.copyContent(one, part)
	default:
		err = copyLink(one, part)
	}
	if err != nil {
		return err
	}
	if replaces {
		if err := w.announceReplaced(one.into, as); err != nil {
			return err
		}
	}
	if err = one.into.Settle(part, as, replaces); err != nil {
		w.moved(-sizeOnDisk(one.details))
		return asNewName(err)
	}
	if areDisks && keepsMarks && one.details.Mode().IsRegular() {
		if lost, err = w.finishFile(one, part, as, replaces); err != nil {
			w.moved(-sizeOnDisk(one.details))
			return err
		}
	}
	made := step{Kind: stepCopied, Key: one.key(), Path: one.path, To: one.into.At(as), Files: 1, Bytes: sizeOnDisk(one.details), ChangedAt: one.details.ModTime(), SourceAt: one.details.ModTime(), IsFinal: replaces || w.moves() || !w.canUndo(one)}
	there, err := one.into.Lstat(as)
	if err == nil {
		made.ChangedAt = there.ModTime()
	}
	w.remember(made)
	w.did(as, 1, 0)
	w.tellLost(one.path, lost)
	if !w.moves() {
		return nil
	}
	if !areDisks && (err != nil || there.Size() != one.details.Size()) {
		return errNotWhole
	}
	return leaveOnlyTheCopy(one)
}

func leaveOnlyTheCopy(one load) error {
	if into, isHere := one.into.(onDisk); isHere {
		if err := syncFolder(into.Root); err != nil {
			return err
		}
	}
	now, err := one.folder.Lstat(one.name)
	if err != nil {
		return err
	}
	if !one.folder.IsSame(now, one.details) || !isSameContent(now, one.details) {
		return errChanged
	}
	return one.folder.Remove(one.name, false)
}

func (w *worker) leaveSource(one load, known step) (isWhole bool) {
	if !w.moves() || known.Kind != stepCopied {
		return true
	}
	details, err := one.folder.Lstat(one.name)
	if errors.Is(err, fs.ErrNotExist) {
		return true
	}
	if err == nil {
		err = w.removeSource(one, known, details)
	}
	if err != nil {
		w.fail(one.path, err)
	}
	return err == nil
}

func (w *worker) removeSource(one load, known step, details fs.FileInfo) error {
	there, err := one.into.Lstat(filepath.Base(known.To))
	if err != nil {
		return err
	}
	isSame := details.Mode().Type() == there.Mode().Type() && sizeOnDisk(details) == known.Bytes && details.ModTime().Equal(known.SourceAt)
	if !isSame || sizeOnDisk(there) != known.Bytes || !there.ModTime().Equal(known.ChangedAt) {
		return errChanged
	}
	one.details = details
	return leaveOnlyTheCopy(one)
}

func (w *worker) cleanUp(folder shelf, part string) error {
	if w.ctx.Err() == nil {
		return removed(folder, part)
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(w.ctx), cleaningPatience)
	defer cancel()
	switch far := folder.(type) {
	case farShelf:
		far.ctx = ctx
		folder = far
	case elsewhere:
		far.ctx, far.isLast = ctx, true
		folder = far
	}
	return removed(folder, part)
}

func removed(folder shelf, name string) error {
	if err := folder.Remove(name, false); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func copyLink(one load, part string) error {
	source, into, _ := one.disks()
	target, err := source.Root.Readlink(one.name)
	if err != nil {
		return err
	}
	return into.Root.Symlink(target, part)
}

func (w *worker) copyContent(one load, part string) (err error) {
	source, into, _ := one.disks()
	from, err := source.Root.Open(one.name)
	if err != nil {
		return err
	}
	defer func() { _ = from.Close() }()
	if opened, err := from.Stat(); err != nil {
		return err
	} else if !os.SameFile(opened, one.details) {
		return errMoved
	}
	to, written, err := w.fill(one, from, into.Root, part)
	if to == nil {
		return err
	}
	if err == nil && w.moves() {
		err = to.Sync()
	}
	err = errors.Join(err, to.Close())
	if err == nil {
		if after, problem := from.Stat(); problem != nil {
			err = problem
		} else if written != one.details.Size() || !isSameContent(after, one.details) {
			err = errChanged
		}
	}
	if err != nil {
		w.moved(-written)
		return err
	}
	into.Dress(part, one.details.Mode().Perm(), one.details.ModTime())
	return nil
}

func (w *worker) fill(one load, from *os.File, into *os.Root, part string) (to *os.File, written int64, err error) {
	if made, isMade := clone(from, into, part); isMade {
		details, err := made.Stat()
		if err == nil {
			written = details.Size()
			w.moved(written)
		}
		return made, written, err
	}
	to, same, err := w.reopen(one, from, into, part)
	if err != nil {
		return to, same, err
	}
	if to == nil {
		if to, err = into.OpenFile(part, os.O_CREATE|os.O_EXCL|os.O_WRONLY, partMode); err != nil {
			return nil, 0, err
		}
	}
	if w.isLarge(one) && !w.isHalf(one) {
		if err = w.keepHalf(&half{Part: one.into.At(part), Key: one.key(), Size: one.details.Size(), ChangedAt: one.details.ModTime()}); err != nil {
			return to, same, err
		}
	}
	written, err = w.pour(from, to)
	if written += same; err != nil {
		return to, written, err
	}
	if missing := keepMarks(from, to); isFull(missing) || w.moves() && errors.Is(missing, errNoFork) {
		err = missing
	}
	return to, written, err
}

func (w *worker) pour(from io.Reader, to io.Writer) (written int64, err error) {
	buffer := make([]byte, copyBuffer)
	for {
		if err := w.ctx.Err(); err != nil {
			return written, err
		}
		read, failure := from.Read(buffer)
		if read > 0 {
			if _, err := to.Write(buffer[:read]); err != nil {
				return written, err
			}
			written += int64(read)
			w.moved(int64(read))
		}
		if errors.Is(failure, io.EOF) {
			return written, nil
		}
		if failure != nil {
			return written, failure
		}
	}
}

func (w *worker) moved(bytes int64) {
	w.change(func(told *job) { told.DoneBytes += bytes })
}

func (w *worker) announcePart(part string) error {
	if w.job.Part == part {
		return nil
	}
	w.jobs.mutex.Lock()
	defer w.jobs.mutex.Unlock()
	w.job.Part = part
	return w.jobs.store.save(w.job.record)
}

func (w *worker) announceReplaced(into shelf, as string) error {
	far, isFar := into.(farShelf)
	if !isFar {
		return nil
	}
	w.jobs.mutex.Lock()
	defer w.jobs.mutex.Unlock()
	w.job.Aside, w.job.Replaces = far.aside(), far.At(as)
	return w.jobs.store.save(w.job.record)
}

func (w *worker) recall(into shelf) error {
	if !w.isAgain {
		return nil
	}
	if far, isFar := into.(farShelf); isFar && w.job.Aside != "" {
		if err := far.change(func(server remote, _ bool) error { return server.putBack(w.job.Aside, w.job.Replaces) }); err != nil {
			return err
		}
	}
	if part := w.job.Part; part != "" && (w.job.Half == nil || w.job.Half.Part != part) {
		if err := into.RemoveAt(part); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	steps, err := w.jobs.store.steps(w.job.ID)
	if err != nil {
		return err
	}
	var files, bytes int64
	for _, one := range steps {
		files, bytes = files+one.Files, bytes+one.Bytes
		if one.Key != "" {
			w.done[one.Key] = one
		}
		w.noteBrought(one)
	}
	w.change(func(told *job) { told.DoneFiles, told.DoneBytes = files, bytes })
	return nil
}
