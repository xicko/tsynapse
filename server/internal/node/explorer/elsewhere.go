package explorer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node/servers"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	computerPrefix = "computer:"
	longestAway    = 24 * time.Hour
	longestPause   = 15 * time.Second
	triesInSilence = 2
	smallestPiece  = 256 << 10
)

type elsewhere struct {
	ctx    context.Context
	worker *worker
	way    *way
	base   string
	folder string
	half   *fs.FileInfo
	isLast bool
}

type glimpse struct {
	name string
	seen nodelink.ExplorerSeen
}

func (g glimpse) Name() string       { return g.name }
func (g glimpse) Size() int64        { return g.seen.SizeBytes }
func (g glimpse) Mode() fs.FileMode  { return fs.FileMode(g.seen.Mode) }
func (g glimpse) ModTime() time.Time { return g.seen.ChangedAt }
func (g glimpse) IsDir() bool        { return g.Mode().IsDir() }
func (glimpse) Sys() any             { return nil }

func (w *worker) openElsewhere(host nodelink.ExplorerHost) (elsewhere, error) {
	at := elsewhere{ctx: w.ctx, worker: w, way: w.wayTo(host), base: strings.TrimSuffix(host.Guest.Folder, "/"), half: new(fs.FileInfo)}
	details, err := at.Lstat(".")
	if err == nil && !details.IsDir() {
		err = errNoFolder
	}
	return at, err
}

func (e elsewhere) ask(next func() (nodelink.ExplorerVisit, []byte)) (seen nodelink.ExplorerSeen, hasTried bool, err error) {
	var silentSince time.Time
	for tries := 1; ; tries++ {
		visit, content := next()
		seen, err = e.way.ask(e.ctx, visit, content)
		if !isAway(err) {
			e.worker.tellAway(false)
			return seen, tries > 1, knownHere(err)
		}
		if e.isLast || e.ctx.Err() != nil {
			return seen, true, errors.Join(errSilentThere, e.ctx.Err())
		}
		if silentSince.IsZero() {
			silentSince = clock.Now()
		}
		if clock.Since(silentSince) > longestAway {
			return seen, true, errSilentThere
		}
		if tries >= triesInSilence {
			e.worker.tellAway(true)
		}
		select {
		case <-e.ctx.Done():
		case <-time.After(min(time.Duration(tries)*untilRetry, longestPause)):
		}
	}
}

func (w *worker) tellAway(isAway bool) {
	w.jobs.mutex.Lock()
	defer w.jobs.mutex.Unlock()
	if w.job.isAway == isAway || w.job.isOver {
		return
	}
	w.job.isAway = isAway
	w.jobs.note(w.job)
	poke.Send(w.jobs.hurry)
}

func knownHere(err error) error {
	switch {
	case nodelink.HasCode(err, nodelink.CodeExplorerMissing):
		return errors.Join(err, fs.ErrNotExist)
	case nodelink.HasCode(err, nodelink.CodeExplorerExists):
		return errors.Join(err, fs.ErrExist)
	case nodelink.HasCode(err, nodelink.CodeExplorerGone):
		return errNotTakenThere
	default:
		return err
	}
}

func (e elsewhere) do(visit nodelink.ExplorerVisit) (seen nodelink.ExplorerSeen, hasTried bool, err error) {
	visit.IsLasting = e.worker.moves()
	return e.ask(func() (nodelink.ExplorerVisit, []byte) { return visit, nil })
}

func shownPath(name string) string {
	if name == "." {
		return ""
	}
	return nodelink.ShownExplorerName(name)
}

func (e elsewhere) At(name string) string { return path.Join(e.base+"/", e.folder, name) }

func (e elsewhere) split(full string) (folder, name string) {
	folder, name = path.Split(strings.TrimPrefix(full, e.base+"/"))
	return strings.TrimSuffix(folder, "/"), name
}

func (e elsewhere) Lstat(name string) (fs.FileInfo, error) { return e.look(e.folder, name) }

func (e elsewhere) LstatAt(full string) (fs.FileInfo, error) { return e.look(e.split(full)) }

func (e elsewhere) look(folder, name string) (fs.FileInfo, error) {
	seen, _, err := e.do(nodelink.ExplorerVisit{Do: nodelink.VisitLook, Folder: nodelink.ShownExplorerName(folder), Name: shownPath(name)})
	if err != nil {
		return nil, err
	}
	found := glimpse{name: name, seen: seen}
	if name == e.worker.partName() {
		*e.half = found
	}
	return found, nil
}

func (elsewhere) IsSame(one, other fs.FileInfo) bool { return farShelf{}.IsSame(one, other) }

func (elsewhere) IsMounted() bool { return false }

func (elsewhere) Names() ([]string, error) { return nil, errNoSuchWork }

func (elsewhere) Read(string, fs.FileInfo) (io.ReadCloser, error) { return nil, errNoSuchWork }

func (elsewhere) Close() error { return nil }

func (e elsewhere) Enter(name string, _ fs.FileInfo) (shelf, error) {
	e.folder = path.Join(e.folder, name)
	return e, nil
}

func (e elsewhere) Mkdir(name string) error {
	_, hasTried, err := e.do(nodelink.ExplorerVisit{Do: nodelink.VisitMake, Folder: nodelink.ShownExplorerName(e.folder), Name: shownPath(name)})
	if hasTried && errors.Is(err, fs.ErrExist) {
		return nil
	}
	return err
}

func (e elsewhere) Dress(name string, mode fs.FileMode, changed time.Time) {
	_, _, _ = e.do(nodelink.ExplorerVisit{Do: nodelink.VisitDress, Folder: nodelink.ShownExplorerName(e.folder), Name: shownPath(name), Mode: uint32(mode), ChangedAt: changed})
}

func (e elsewhere) Settle(_, as string, replaces bool) error {
	_, hasTried, err := e.do(nodelink.ExplorerVisit{Do: nodelink.VisitSettle, Folder: nodelink.ShownExplorerName(e.folder), Name: shownPath(as), Replaces: replaces})
	if !hasTried || !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	there, err := e.Lstat(as)
	if err == nil && (*e.half == nil || !isSameContent(there, *e.half)) {
		err = errBrokeOff
	}
	return err
}

func (e elsewhere) Remove(name string, _ bool) error { return e.RemoveAt(e.At(name)) }

func (e elsewhere) RemoveAt(full string) error {
	if path.Base(full) != e.worker.partName() {
		return errNoSuchWork
	}
	_, _, err := e.do(nodelink.ExplorerVisit{Do: nodelink.VisitDrop})
	return err
}

func (e elsewhere) Write(_ string, one servers.Upload) error {
	buffer := make([]byte, min(one.Size+1, nodelink.LargestExplorerPiece))
	for offset := int64(0); ; {
		count, err := io.ReadFull(one.Content, buffer)
		isEnd := errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
		if err != nil && !isEnd {
			return err
		}
		if err := e.put(buffer[:count], offset, isEnd, one); err != nil {
			return err
		}
		if isEnd {
			return nil
		}
		offset += int64(count)
	}
}

func (e elsewhere) put(content []byte, offset int64, isEnd bool, one servers.Upload) error {
	for isFirst := true; isFirst || len(content) > 0; isFirst = false {
		size, hasBegun := len(content), false
		_, _, err := e.ask(func() (nodelink.ExplorerVisit, []byte) {
			if hasBegun && size > smallestPiece {
				size = max(size/2, smallestPiece)
			}
			hasBegun = true
			sum := sha256.Sum256(content[:size])
			return nodelink.ExplorerVisit{
				Do: nodelink.VisitPut, Folder: nodelink.ShownExplorerName(e.folder), Offset: offset, SHA256: hex.EncodeToString(sum[:]),
				IsEnd: isEnd && size == len(content), IsLasting: one.IsOnlyCopy, Mode: uint32(one.Mode), ChangedAt: one.Changed,
			}, content[:size]
		})
		if nodelink.HasCode(err, nodelink.CodeExplorerStale) {
			return errBrokeOff
		}
		if err != nil {
			return err
		}
		content, offset = content[size:], offset+int64(size)
	}
	return nil
}

func (w *worker) sayGoodbye() {
	w.jobs.mutex.Lock()
	host, isOver := w.job.Host, w.job.isOver
	w.jobs.mutex.Unlock()
	if host == nil || !isOver {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(w.ctx), cleaningPatience)
	defer cancel()
	if _, err := w.wayTo(*host).throughHub(ctx, nodelink.ExplorerVisit{Guest: host.Guest.ID, Do: nodelink.VisitLeave}, nil); err != nil {
		w.jobs.logger.Debug("the other computer did not hear that a job is over", "reason", err)
	}
}
