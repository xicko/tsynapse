package explorer

import (
	"errors"
	"io"
	"io/fs"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/servers"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	transferPatience = time.Minute
	noForeignWrite   = 0o022
	alwaysMine       = 0o400
	alwaysMineInside = 0o700
)

type transfer struct {
	remote

	hangs *time.Timer
	done  func()
}

func (f farShelf) begin() (*transfer, error) {
	server, err := f.book.find(f.spot.PlaceID)
	if err != nil {
		return nil, err
	}
	session, done, err := f.book.pool.Use(f.ctx, server)
	if err != nil {
		return nil, err
	}
	hangs := time.AfterFunc(transferPatience, func() { f.book.pool.Drop(server.ID) })
	return &transfer{remote: remote{Session: session, ctx: f.ctx}, hangs: hangs, done: done}, nil
}

func (t *transfer) goesOn() { t.hangs.Reset(transferPatience) }

func (t *transfer) end() {
	t.hangs.Stop()
	t.done()
}

type arriving struct {
	*transfer

	file servers.File
	part io.ReadCloser
}

func (a arriving) Read(into []byte) (int, error) {
	count, err := a.part.Read(into)
	a.goesOn()
	if err != nil && !errors.Is(err, io.EOF) {
		err = saidThere(servers.Problem(err))
	}
	return count, err
}

func (a arriving) Close() error {
	defer a.end()
	return errors.Join(a.part.Close(), a.file.Close())
}

func (f farShelf) Read(name string, seen fs.FileInfo) (io.ReadCloser, error) {
	way, err := f.begin()
	if err != nil {
		return nil, err
	}
	file, err := way.Open(f.At(name))
	if err != nil {
		way.end()
		return nil, saidThere(servers.Problem(err))
	}
	part, err := file.Part(0, seen.Size())
	if err != nil {
		defer way.end()
		return nil, errors.Join(saidThere(servers.Problem(err)), file.Close())
	}
	return arriving{transfer: way, file: file, part: part}, nil
}

type leaving struct {
	*transfer

	content io.Reader
}

func (l leaving) Read(into []byte) (int, error) {
	l.goesOn()
	defer l.goesOn()
	return l.content.Read(into)
}

func (f farShelf) Write(name string, one servers.Upload) error {
	way, err := f.begin()
	if err != nil {
		return err
	}
	defer way.end()
	one.Content = leaving{transfer: way, content: one.Content}
	return saidThere(way.Write(f.At(name), one))
}

type carried struct {
	worker *worker
	from   io.Reader
	count  int64
	err    error
}

func (c *carried) Read(into []byte) (int, error) {
	if err := c.worker.ctx.Err(); err != nil {
		c.err = err
		return 0, err
	}
	count, err := c.from.Read(into)
	c.count += int64(count)
	c.worker.moved(int64(count))
	if err != nil && !errors.Is(err, io.EOF) {
		c.err = err
	}
	return count, err
}

func (l load) disks() (from, into onDisk, areDisks bool) {
	from, isFrom := l.folder.(onDisk)
	into, isInto := l.into.(onDisk)
	return from, into, isFrom && isInto
}

func (l load) isInto() bool {
	_, isHere := l.into.(onDisk)
	return isHere
}

func (w *worker) canUndo(one load) bool {
	_, _, areDisks := one.disks()
	return areDisks || one.isInto() && !w.moves()
}

func (l load) onOneServer() (from, into farShelf, isOne bool) {
	from, isFrom := l.folder.(farShelf)
	into, isInto := l.into.(farShelf)
	return from, into, isFrom && isInto && from.spot.PlaceID == into.spot.PlaceID
}

func (l load) isAlreadyThere(there fs.FileInfo) bool {
	if _, _, areDisks := l.disks(); areDisks {
		return l.into.IsSame(there, l.details)
	}
	from, into, isOne := l.onOneServer()
	return isOne && isSamePath(from.At(l.name), into.At(l.wanted()), from.isUnix)
}

func isSamePath(one, other string, isUnix bool) bool {
	return one == other || !isUnix && strings.EqualFold(one, other)
}

func modeOf(details fs.FileInfo) fs.FileMode {
	if details.IsDir() {
		return details.Mode().Perm()&^noForeignWrite | alwaysMineInside
	}
	return details.Mode().Perm()&^noForeignWrite | alwaysMine
}

func timeOf(details fs.FileInfo) time.Time {
	if changed := details.ModTime(); changed.Unix() > 0 {
		return changed
	}
	return time.Now()
}

func (w *worker) bringAcross(one load, part string) (lost, err error) {
	if lost, err = lostOutside(one); err != nil || w.moves() && errors.Is(lost, errNoFork) {
		return nil, errors.Join(err, lost)
	}
	for tries := 1; ; tries++ {
		if err = w.send(one, part); !isCut(err) || tries == mostTries {
			break
		}
		select {
		case <-w.ctx.Done():
			return nil, err
		case <-time.After(untilRetry):
		}
		if err := removed(one.into, part); err != nil {
			return nil, err
		}
	}
	if err == nil && w.moves() {
		if _, seen := one.folder.LstatAt(one.folder.At(part)); seen == nil {
			err = errIntoItself
		}
	}
	if errors.Is(lost, errNoFork) {
		lost = errors.Join(lost, errCutFork)
	}
	return lost, err
}

func lostOutside(one load) (lost, err error) {
	from, isHere := one.folder.(onDisk)
	if !isHere {
		return nil, nil
	}
	file, err := from.Root.Open(one.name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	return marksOutside(file), nil
}

func (w *worker) send(one load, part string) error {
	from, err := one.folder.Read(one.name, one.details)
	if err != nil {
		return err
	}
	content := &carried{worker: w, from: from}
	err = one.into.Write(part, servers.Upload{Content: content, Size: one.details.Size(), Mode: modeOf(one.details), Changed: timeOf(one.details), IsOnlyCopy: w.moves()})
	if content.err != nil {
		err = content.err
	}
	_ = from.Close()
	if err == nil {
		err = w.compare(one, part, content.count)
	}
	if err != nil {
		w.moved(-content.count)
	}
	return err
}

func (w *worker) compare(one load, part string, count int64) error {
	now, err := one.folder.Lstat(one.name)
	if err != nil {
		return err
	}
	if count != one.details.Size() || !one.folder.IsSame(now, one.details) || !isSameContent(now, one.details) {
		return errChanged
	}
	there, err := one.into.Lstat(part)
	if err == nil && there.Size() != count {
		err = errNotWhole
	}
	return err
}

func (w *worker) isInside(at stop, into shelf) (bool, error) {
	if isPacked(at.folder) {
		return false, nil
	}
	from, isFrom := at.folder.(onDisk)
	to, isTo := into.(onDisk)
	if isFrom && isTo {
		return holds(from.At(at.name), []string{to.Path}), nil
	}
	details, err := at.folder.Lstat(at.name)
	if err != nil || !details.IsDir() {
		return false, err
	}
	if one, two, isOne := (load{stop: at, into: into}).onOneServer(); isOne && isBelow(one.At(at.name), two.folder, one.isUnix) {
		return true, nil
	}
	return w.isSeenInside(at, into)
}

func isBelow(folder, inside string, isUnix bool) bool {
	folder = strings.TrimSuffix(folder, "/") + "/"
	inside = strings.TrimSuffix(inside, "/") + "/"
	return len(inside) >= len(folder) && isSamePath(inside[:len(folder)], folder, isUnix)
}

func (w *worker) isSeenInside(at stop, into shelf) (isSeen bool, err error) {
	parts := strings.Split(filepath.ToSlash(into.At(".")), "/")
	part, isWritten := w.partName(), false
	for index, one := range parts {
		if folded(one) != folded(filepath.Base(at.real)) {
			continue
		}
		if !isWritten {
			if err := w.announcePart(into.At(part)); err != nil {
				return false, err
			}
			defer func() { err = errors.Join(err, w.cleanUp(into, part)) }()
			if err := into.Write(part, servers.Upload{Content: strings.NewReader(""), Mode: partMode, Changed: time.Now()}); err != nil {
				return false, err
			}
			isWritten = true
		}
		if _, err := at.folder.LstatAt(at.folder.At(path.Join(append([]string{at.name}, append(parts[index+1:], part)...)...))); err == nil {
			return true, nil
		}
	}
	return false, nil
}

func (w *worker) partName() string { return partStart + w.job.ID + partEnd }

func (w *worker) show(at shelf, details fs.FileInfo) nodelink.ExplorerEntry {
	if _, isHere := at.(onDisk); isHere {
		return w.glance(w.ctx).entry(at.At("."), details)
	}
	return remoteEntry(details)
}
