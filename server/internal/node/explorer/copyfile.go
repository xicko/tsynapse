package explorer

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/xicko/tsynapse/server/internal/node/freename"
)

const (
	partStart  = ".tsynapse-"
	partEnd    = ".part"
	copyBuffer = 1 << 20
	partMode   = 0o600
)

func (w *worker) bringFile(one load, as string, replaces bool) (err error) {
	part := partStart + w.job.ID + partEnd
	if err := w.announcePart(filepath.Join(one.into.Path, part)); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, removed(one.into.Root, part))
		}
	}()
	switch mode := one.details.Mode(); {
	case mode.IsRegular():
		err = w.copyContent(one, part)
	case mode.Type() == fs.ModeSymlink:
		err = copyLink(one, part)
	default:
		return errNoFile
	}
	if err != nil {
		return err
	}
	if replaces {
		err = one.into.Root.Rename(part, as)
	} else {
		err = freename.Move(one.into.Folder, part, one.into.Folder, as)
	}
	if err != nil {
		w.moved(-sizeOnDisk(one.details))
		return asNewName(err)
	}
	var lost error
	if keepsMarks && one.details.Mode().IsRegular() {
		if lost, err = w.finishFile(one, part, as, replaces); err != nil {
			w.moved(-sizeOnDisk(one.details))
			return err
		}
	}
	made := step{Kind: stepCopied, Key: one.key(), Path: one.path, To: filepath.Join(one.into.Path, as), Files: 1, Bytes: sizeOnDisk(one.details), ChangedAt: one.details.ModTime(), SourceAt: one.details.ModTime(), IsFinal: replaces || w.moves()}
	if there, err := one.into.Root.Lstat(as); err == nil {
		made.ChangedAt = there.ModTime()
	}
	w.remember(made)
	w.did(as, 1, 0)
	w.tellLost(one.path, lost)
	if w.moves() {
		return leaveOnlyTheCopy(one)
	}
	return nil
}

func leaveOnlyTheCopy(one load) error {
	if err := syncFolder(one.into.Root); err != nil {
		return err
	}
	now, err := one.from.Root.Lstat(one.name)
	if err != nil {
		return err
	}
	if !os.SameFile(now, one.details) || !isSameContent(now, one.details) {
		return errChanged
	}
	return one.from.Root.Remove(one.name)
}

func (w *worker) leaveSource(one load, known step) (isWhole bool) {
	if !w.moves() || known.Kind != stepCopied {
		return true
	}
	details, err := one.from.Root.Lstat(one.name)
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
	there, err := one.into.Root.Lstat(filepath.Base(known.To))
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

func removed(folder *os.Root, name string) error {
	if err := folder.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func copyLink(one load, part string) error {
	target, err := one.from.Root.Readlink(one.name)
	if err != nil {
		return err
	}
	return one.into.Root.Symlink(target, part)
}

func (w *worker) copyContent(one load, part string) (err error) {
	from, err := one.from.Root.Open(one.name)
	if err != nil {
		return err
	}
	defer func() { _ = from.Close() }()
	if opened, err := from.Stat(); err != nil {
		return err
	} else if !os.SameFile(opened, one.details) {
		return errMoved
	}
	to, written, err := w.fill(from, one, part)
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
	_ = one.into.Root.Chmod(part, one.details.Mode().Perm())
	_ = one.into.Root.Chtimes(part, one.details.ModTime(), one.details.ModTime())
	return nil
}

func (w *worker) fill(from *os.File, one load, part string) (to *os.File, written int64, err error) {
	if made, isMade := clone(from, one.into.Root, part); isMade {
		details, err := made.Stat()
		if err == nil {
			written = details.Size()
			w.moved(written)
		}
		return made, written, err
	}
	if to, err = one.into.Root.OpenFile(part, os.O_CREATE|os.O_EXCL|os.O_WRONLY, partMode); err != nil {
		return nil, 0, err
	}
	if written, err = w.pour(from, to); err != nil {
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

func (w *worker) recall() error {
	if !w.isAgain {
		return nil
	}
	if part := w.job.Part; part != "" {
		if err := os.Remove(part); err != nil && !errors.Is(err, fs.ErrNotExist) {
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
