package explorer

import (
	"errors"
	"hash"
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
	book := f.worker.book
	server, err := book.find(f.spot.PlaceID)
	if err != nil {
		return nil, err
	}
	session, done, err := book.pool.Use(f.ctx, server)
	if err != nil {
		return nil, err
	}
	hangs := time.AfterFunc(transferPatience, func() { book.pool.Drop(server.ID) })
	return &transfer{remote: remote{Session: session, ctx: f.ctx}, hangs: hangs, done: done}, nil
}

func (t *transfer) goesOn() { t.hangs.Reset(transferPatience) }

func (t *transfer) end() {
	t.hangs.Stop()
	t.done()
}

type arriving struct {
	farShelf

	name  string
	seen  fs.FileInfo
	at    int64
	until int64
	end   []byte
	way   *transfer
	file  servers.File
	part  io.ReadCloser

	hasBegun bool
}

func (a *arriving) open() (err error) {
	way, err := a.begin()
	if err != nil {
		return err
	}
	a.way = way
	defer func() {
		if err != nil {
			err = errors.Join(saidThere(servers.Problem(err)), a.leave())
		}
	}()
	if a.file, err = way.Open(a.At(a.name)); err != nil {
		return err
	}
	if a.hasBegun {
		now, err := way.Look(a.At(a.name))
		if err != nil {
			return err
		}
		if !isSameContent(now, a.seen) {
			return errChanged
		}
	}
	a.hasBegun = true
	begin := a.at - int64(len(a.end))
	part, err := a.file.Part(begin, a.until-begin)
	if err != nil {
		return err
	}
	a.part = servers.Whole(part, a.until-begin)
	return start{end: a.end}.follows(a.part)
}

func (a *arriving) leave() error {
	var err error
	if a.part != nil {
		err = a.part.Close()
	}
	if a.file != nil {
		err = errors.Join(err, a.file.Close())
	}
	if a.way != nil {
		a.way.end()
	}
	a.part, a.file, a.way = nil, nil, nil
	return err
}

func (a *arriving) openAgain() error {
	for {
		err := a.open()
		if err == nil || !a.worker.awaits(err) {
			return err
		}
	}
}

func (a *arriving) Read(into []byte) (int, error) {
	for {
		if a.at >= a.until {
			return 0, io.EOF
		}
		if a.part == nil {
			if err := a.openAgain(); err != nil {
				if errors.Is(err, errOtherPart) {
					err = errChanged
				}
				return 0, err
			}
		}
		count, err := a.part.Read(into)
		a.way.goesOn()
		if count > 0 {
			a.took(into[:count])
			return count, nil
		}
		if err == nil {
			continue
		}
		err = saidThere(err)
		_ = a.leave()
		if !a.worker.awaits(err) {
			return 0, err
		}
	}
}

func (a *arriving) took(content []byte) {
	a.worker.isBack()
	a.at += int64(len(content))
	a.end = append(a.end, content[max(0, len(content)-endOfRead):]...)
	a.end = append(a.end[:0], a.end[max(0, len(a.end)-endOfRead):]...)
}

func (a *arriving) Close() error {
	_ = a.leave()
	return nil
}

func (f farShelf) Read(name string, seen fs.FileInfo, from start) (io.ReadCloser, error) {
	until := seen.Size()
	if from.length > 0 {
		until = min(until, from.at+from.length)
	}
	made := &arriving{farShelf: f, name: name, seen: seen, at: from.at, until: until, end: from.end, hasBegun: from.at > 0}
	if err := made.openAgain(); err != nil {
		return nil, err
	}
	return made, nil
}

func (f farShelf) GoesOn() bool {
	server, err := f.worker.book.find(f.spot.PlaceID)
	return err == nil && servers.CanGoOn(server.Kind)
}

type leaving struct {
	*transfer

	content io.Reader
}

func (l leaving) Read(into []byte) (int, error) {
	l.hangs.Stop()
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
	sum    hash.Hash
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
	if c.sum != nil {
		_, _ = c.sum.Write(into[:count])
	}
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
	err = w.sendWhole(one, part)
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

func (w *worker) sendWhole(one load, part string) (err error) {
	var so progress
	var sent, counted int64
	defer func() {
		if err != nil {
			w.moved(-counted)
		}
		w.goesOn()
	}()
	for hasTried := false; ; hasTried = true {
		sent, err = w.send(one, part, hasTried, &counted)
		if errors.Is(err, errOtherPart) {
			if err = w.dropHalf(one.into); err != nil {
				return err
			}
			continue
		}
		if hasTried && nodelink.HasCode(explained(err), nodelink.CodeExplorerBusy) {
			err = errors.Join(servers.ErrUnreachable, err)
		}
		if !w.sendsAgain(&so, sent, err) {
			return err
		}
	}
}

func (w *worker) openSource(one load, begin start) (io.ReadCloser, error) {
	source, isIn := one.folder.(packedShelf)
	if !isIn || !isServer(source.spot.PlaceID) {
		return one.folder.Read(one.name, one.details, begin)
	}
	from, _, err := again(w, func() (io.ReadCloser, bool, error) {
		from, err := source.Read(one.name, one.details, begin)
		return from, true, err
	})
	return from, err
}

func (w *worker) send(one load, part string, hasTried bool, counted *int64) (sent int64, err error) {
	begin, err := w.startOf(one, part, hasTried)
	if err != nil {
		return 0, err
	}
	from, err := w.openSource(one, begin)
	if err != nil {
		return 0, err
	}
	content := &carried{worker: w, from: from, count: begin.at}
	upload := servers.Upload{Content: content, Size: one.details.Size(), Mode: modeOf(one.details), Changed: timeOf(one.details), IsOnlyCopy: w.moves(), At: begin.at}
	if w.isLarge(one) && one.into.GoesOn() {
		if content.sum, err = sumFrom(begin.sum); err != nil {
			return 0, errors.Join(errOtherPart, from.Close())
		}
		upload.Piece, upload.Kept = w.jobs.piece, func(at int64) { w.keepUpTo(one, at, content.sum) }
	}
	w.moved(begin.at - *counted)
	err = one.into.Write(part, upload)
	*counted = content.count
	if content.err != nil {
		err = content.err
	} else if begin.at > 0 && errors.Is(err, fs.ErrPermission) {
		err = errOtherPart
	}
	_ = from.Close()
	if err == nil {
		err = w.compare(one, part, content.count)
	}
	if err == nil && begin.at > 0 {
		err = w.isPutTogether(one, part, begin.at, content.sum)
	}
	return content.count, err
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
	part, isWritten := w.probeName(), false
	for index, one := range parts {
		if folded(one) != folded(filepath.Base(at.real)) {
			continue
		}
		if !isWritten {
			if err := w.announcePart(into.At(part)); err != nil {
				return false, err
			}
			defer func() { err = errors.Join(err, w.cleanUp(into, part)) }()
			if err := w.probe(into, part); err != nil {
				return false, err
			}
			isWritten = true
		}
		if _, err := at.folder.LstatAt(at.folder.At(path.Join(append([]string{at.name}, append(parts[index+1:], part)...)...))); err == nil {
			return true, nil
		} else if isCut(err) {
			return false, err
		}
	}
	return false, nil
}

func (w *worker) probe(into shelf, part string) error {
	var so progress
	defer w.goesOn()
	for {
		err := into.Write(part, servers.Upload{Content: strings.NewReader(""), Mode: partMode, Changed: time.Now(), IsOnlyCopy: true})
		if !w.sendsAgain(&so, 0, err) {
			return err
		}
		if err := removed(into, part); err != nil {
			return err
		}
	}
}

func (w *worker) partName() string { return partStart + w.job.ID + partEnd }

func (w *worker) probeName() string { return partStart + w.job.ID + probeEnd }

func (w *worker) show(at shelf, details fs.FileInfo) nodelink.ExplorerEntry {
	if _, isHere := at.(onDisk); isHere {
		return w.glance(w.ctx).entry(at.At("."), details)
	}
	return remoteEntry(details)
}
