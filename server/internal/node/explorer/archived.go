package explorer

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/archives"
	"github.com/xicko/tsynapse/server/internal/node/private"
	"github.com/xicko/tsynapse/server/internal/node/servers"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	listPatience   = 8 * time.Second
	insidePatience = diskPatience - time.Second
	askedAgain     = 30 * time.Second
	mostArchives   = 8
	mostPacked     = 2 * archives.MostEntries
)

type packed struct {
	servers.File

	size    int64
	version string
	real    string
	hangs   func()
}

func (p packed) Size() int64 { return p.size }

func (p packed) Part(offset, length int64) (io.ReadCloser, error) {
	part, err := p.File.Part(offset, length)
	if err != nil || p.hangs == nil {
		return part, err
	}
	return watched{ReadCloser: servers.Whole(part, length), hangs: p.hangs}, nil
}

type localFile struct{ *os.File }

func (l localFile) Part(offset, length int64) (io.ReadCloser, error) {
	return io.NopCloser(io.NewSectionReader(l.File, offset, length)), nil
}

type watched struct {
	io.ReadCloser

	hangs func()
}

func (w watched) Read(into []byte) (int, error) {
	late := time.AfterFunc(transferPatience, w.hangs)
	defer late.Stop()
	count, err := w.ReadCloser.Read(into)
	if err == nil || errors.Is(err, io.EOF) {
		return count, err
	}
	return count, saidThere(err)
}

type shownArchive struct {
	done    chan struct{}
	archive *archives.Archive
	err     error
	stop    context.CancelFunc
	forget  *time.Timer
}

type shownArchives struct {
	mutex sync.Mutex
	kept  map[string]*shownArchive
	order []string
}

func newShownArchives() *shownArchives {
	return &shownArchives{kept: map[string]*shownArchive{}}
}

func (s *shownArchives) join(key string, read func(ctx context.Context) (*archives.Archive, error)) *shownArchive {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if known, isKept := s.kept[key]; isKept {
		known.forget.Reset(known.patience())
		return known
	}
	ctx, stop := context.WithCancel(context.Background())
	made := &shownArchive{done: make(chan struct{}), stop: stop}
	made.forget = time.AfterFunc(askedAgain, func() { s.drop(key, made) })
	s.kept[key] = made
	go func() {
		defer close(made.done)
		made.archive, made.err = read(ctx)
		s.finished(key, made)
	}()
	return made
}

func (s *shownArchive) patience() time.Duration {
	select {
	case <-s.done:
		return keptFor
	default:
		return askedAgain
	}
}

func (s *shownArchives) finished(key string, made *shownArchive) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.kept[key] != made {
		return
	}
	if made.err != nil {
		s.remove(key)
		return
	}
	made.forget.Reset(keptFor)
	s.order = append(s.order, key)
	for len(s.order) > 1 && (len(s.order) > mostArchives || s.entries() > mostPacked) {
		s.remove(s.order[0])
	}
}

func (s *shownArchives) entries() int {
	all := 0
	for _, key := range s.order {
		all += s.kept[key].archive.Entries()
	}
	return all
}

func (s *shownArchives) drop(key string, made *shownArchive) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.kept[key] == made {
		s.remove(key)
	}
}

func (s *shownArchives) remove(key string) {
	known := s.kept[key]
	known.forget.Stop()
	known.stop()
	delete(s.kept, key)
	for index, other := range s.order {
		if other == key {
			s.order = append(s.order[:index], s.order[index+1:]...)
			return
		}
	}
}

func (s *shownArchives) clear() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	for key := range s.kept {
		s.remove(key)
	}
}

type archivist struct {
	computer computer
	book     *book
	shown    *shownArchives
}

func (a archivist) open(ctx context.Context, spot nodelink.ExplorerSpot) (packed, error) {
	if isServer(spot.PlaceID) {
		return a.openFar(ctx, spot)
	}
	return handedOver(func(hand *handover[packed]) (packed, error) {
		return through(ctx, spot, diskPatience, func() (packed, error) {
			file, details, err := a.computer.openFile(ctx, spot)
			if err != nil {
				return packed{}, err
			}
			return hand.offer(packed{File: localFile{file}, size: details.Size(), version: versionOf(details), real: file.Name()})
		})
	})
}

func (a archivist) openFar(ctx context.Context, spot nodelink.ExplorerSpot) (packed, error) {
	server, err := a.book.find(spot.PlaceID)
	if err != nil {
		return packed{}, err
	}
	borrowed, err := a.book.borrow(ctx, spot, func(farFile, fs.FileInfo) (io.ReadCloser, error) { return nil, nil })
	if err != nil {
		return packed{}, err
	}
	return packed{File: borrowed, size: borrowed.details.Size(), version: remoteVersion(borrowed.details), real: borrowed.real, hangs: func() { a.book.pool.Drop(server.ID) }}, nil
}

type inArchive struct {
	archivist

	spot    nodelink.ExplorerSpot
	version string
	real    string
	size    int64
	archive *archives.Archive
	entry   *archives.Entry
	inside  string
}

func (a archivist) enter(ctx context.Context, spot nodelink.ExplorerSpot, isFolder bool, patience time.Duration) (at inArchive, isIn bool, err error) {
	parts := strings.Split(spot.Path, "/")
	for index, part := range parts {
		kind := archives.KindOf(part)
		if kind == archives.None || index == len(parts)-1 && !isFolder {
			continue
		}
		outer := nodelink.ExplorerSpot{PlaceID: spot.PlaceID, Path: strings.Join(parts[:index+1], "/")}
		at, err := a.read(ctx, outer, kind, patience)
		if errors.Is(err, errNoFile) {
			continue
		}
		if err != nil {
			return inArchive{}, false, err
		}
		inside, isPath := nodelink.ExplorerPathOnDisk(strings.Join(parts[index+1:], "/"))
		if !isPath {
			return inArchive{}, false, errBadName
		}
		found, isThere := at.archive.Find(inside)
		if !isThere {
			return inArchive{}, false, errMissing
		}
		at.entry, at.inside = found, inside
		return at, true, nil
	}
	return inArchive{}, false, nil
}

func (a archivist) read(ctx context.Context, spot nodelink.ExplorerSpot, kind archives.Kind, patience time.Duration) (inArchive, error) {
	file, err := a.open(ctx, spot)
	if err != nil {
		return inArchive{}, err
	}
	defer func() { _ = file.Close() }()
	at := inArchive{archivist: a, spot: spot, version: file.version, real: file.real, size: file.size}
	key := strings.Join([]string{spot.PlaceID, spot.Path, file.version}, "\n")
	late := time.After(patience)
	if patience == 0 {
		late = nil
	}
	for {
		reading := a.shown.join(key, func(ctx context.Context) (*archives.Archive, error) { return archives.Read(ctx, kind, at.again) })
		select {
		case <-reading.done:
			if reading.err != nil {
				return inArchive{}, reading.err
			}
			at.archive = reading.archive
			return at, nil
		case <-ctx.Done():
			return inArchive{}, ctx.Err()
		case <-late:
			return inArchive{}, errReading
		case <-time.After(askedAgain / 2):
		}
	}
}

func (i inArchive) again(ctx context.Context) (archives.File, error) {
	file, err := i.open(ctx, i.spot)
	if err != nil {
		return nil, err
	}
	if file.version != i.version {
		return nil, errors.Join(errChanged, file.Close())
	}
	return file, nil
}

func (i inArchive) entryOf(one *archives.Entry) nodelink.ExplorerEntry {
	entry := remoteEntry(one)
	if entry.Kind == kindLink {
		entry.LeadsTo = toNothing
	}
	entry.HasThumbnail = entry.Kind == kindFile && i.isDrawn(one)
	return entry
}

func (i inArchive) isDrawn(one *archives.Entry) bool {
	return !isServer(i.spot.PlaceID) && !i.archive.IsReadInOrder() && isDrawable(one.Name(), one.Size())
}

func (i inArchive) isPrivate() bool {
	return private.IsPrivate(i.real) || i.inside != "" && private.IsPrivate(i.inside)
}

func (i inArchive) versionInside() string {
	return shortSum("%s %q %d", i.version, i.inside, i.entry.Size())
}

func (i inArchive) list(asked nodelink.ExplorerList) (*list, error) {
	if !i.entry.IsDir() {
		return nil, errNoFolder
	}
	entries := make([]nodelink.ExplorerEntry, len(i.entry.Children()))
	for index, one := range i.entry.Children() {
		entries[index] = i.entryOf(one)
	}
	made := listOf(asked, entries, false)
	made.archive = i.spot.Path
	if i.inside == "" {
		made.notShown = i.notShown()
	}
	return made, nil
}

func (i inArchive) notShown() *nodelink.ExplorerNotShown {
	count, err := i.archive.NotShown()
	if count == 0 {
		return nil
	}
	why := "several"
	switch {
	case errors.Is(err, archives.ErrLeadsOut):
		why = "leads_out"
	case errors.Is(err, archives.ErrTwice), errors.Is(err, archives.ErrLink):
		why = "twice"
	case errors.Is(err, archives.ErrBadName):
		why = "too_long"
	}
	return &nodelink.ExplorerNotShown{Count: count, Why: why}
}

func (i inArchive) look() nodelink.ExplorerDetails {
	return nodelink.ExplorerDetails{ExplorerEntry: i.entryOf(i.entry), Target: nodelink.ShownExplorerName(i.entry.Target()), IsPrivate: i.isPrivate()}
}

func soonInside[Answer any](ctx context.Context, i inArchive, work func(ctx context.Context) (Answer, error)) (Answer, error) {
	return through(ctx, i.spot, diskPatience, func() (Answer, error) { return soon(ctx, work) })
}

func soon[Answer any](ctx context.Context, work func(ctx context.Context) (Answer, error)) (Answer, error) {
	ctx, cancel := context.WithTimeoutCause(ctx, insidePatience, errFarInside)
	defer cancel()
	answer, err := work(ctx)
	if err != nil && errors.Is(context.Cause(ctx), errFarInside) {
		err = errFarInside
	}
	return answer, err
}

func (i inArchive) describeFile(ctx context.Context) (nodelink.ExplorerOpened, error) {
	start, err := soonInside(ctx, i, func(ctx context.Context) ([]byte, error) {
		return i.archive.Start(ctx, i.again, i.entry, startBytes)
	})
	return nodelink.ExplorerOpened{Name: nodelink.ShownExplorerName(i.entry.Name()), SizeBytes: i.entry.Size(), Version: i.versionInside(), Start: start, IsPrivate: i.isPrivate()}, err
}

func (i inArchive) openPart(ctx context.Context, asked nodelink.ExplorerRead) (io.ReadCloser, error) {
	if asked.Version != i.versionInside() || asked.Length > i.entry.Size()-asked.Offset {
		return nil, errChanged
	}
	return handedOver(func(hand *handover[io.ReadCloser]) (io.ReadCloser, error) {
		return soonInside(ctx, i, func(ctx context.Context) (io.ReadCloser, error) {
			content, err := i.archive.Open(ctx, i.again, i.entry, asked.Offset, asked.Length)
			if err != nil {
				return nil, err
			}
			return hand.offer(content)
		})
	})
}

func (i inArchive) draw(ctx context.Context) (nodelink.ExplorerThumbnail, error) {
	if !i.isDrawn(i.entry) {
		return nodelink.ExplorerThumbnail{}, errNoDrawing
	}
	drawn, err := soon(ctx, func(ctx context.Context) ([]byte, error) {
		opened, err := i.archive.Open(ctx, i.again, i.entry, 0, i.entry.Size())
		if err != nil {
			return nil, err
		}
		defer func() { _ = opened.Close() }()
		return drawnFrom(ctx, opened)
	})
	return nodelink.ExplorerThumbnail{JPEG: drawn, IsPrivate: i.isPrivate()}, err
}

type packedShelf struct {
	inArchive

	folder *archives.Entry
	ctx    context.Context
}

func (p packedShelf) At(name string) string { return path.Join(p.real, p.inside, name) }

func (p packedShelf) child(name string) (*archives.Entry, error) {
	if name == "." {
		return p.folder, nil
	}
	found, isThere := p.archive.Find(path.Join(p.inside, name))
	if !isThere {
		return nil, fs.ErrNotExist
	}
	return found, nil
}

func (p packedShelf) Lstat(name string) (fs.FileInfo, error) {
	found, err := p.child(name)
	if err != nil {
		return nil, err
	}
	return found, nil
}

func (packedShelf) LstatAt(string) (fs.FileInfo, error) { return nil, fs.ErrNotExist }

func (packedShelf) IsSame(one, other fs.FileInfo) bool { return one == other }

func (p packedShelf) Names() ([]string, error) {
	names := make([]string, len(p.folder.Children()))
	for index, one := range p.folder.Children() {
		names[index] = one.Name()
	}
	return names, nil
}

func (p packedShelf) Enter(name string, _ fs.FileInfo) (shelf, error) {
	found, err := p.child(name)
	if err != nil {
		return nil, err
	}
	p.folder, p.inside = found, path.Join(p.inside, name)
	return p, nil
}

func (packedShelf) IsMounted() bool { return false }

func (p packedShelf) Read(name string, _ fs.FileInfo, from start) (io.ReadCloser, error) {
	found, err := p.child(name)
	if err != nil {
		return nil, err
	}
	content, err := p.archive.Open(p.ctx, p.again, found, 0, found.Size())
	if err != nil || from.at == 0 {
		return content, err
	}
	if _, err = io.CopyN(io.Discard, content, from.at-int64(len(from.end))); err == nil {
		err = from.follows(content)
	} else if errors.Is(err, io.EOF) {
		err = errOtherPart
	}
	if err != nil {
		return nil, errors.Join(err, content.Close())
	}
	return content, nil
}

func (packedShelf) GoesOn() bool { return false }

func (packedShelf) Write(string, servers.Upload) error { return errOnlyRead }

func (packedShelf) Settle(string, string, bool) error { return errOnlyRead }

func (packedShelf) Dress(string, fs.FileMode, time.Time) {}

func (packedShelf) Mkdir(string) error { return errOnlyRead }

func (packedShelf) Remove(string, bool) error { return errOnlyRead }

func (packedShelf) RemoveAt(string) error { return errOnlyRead }

func (packedShelf) Close() error { return nil }
