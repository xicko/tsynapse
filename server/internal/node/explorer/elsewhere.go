package explorer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"path"
	"strings"
	"time"

	"golang.org/x/text/unicode/norm"

	"github.com/xicko/tsynapse/server/internal/node/servers"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	computerPrefix = "computer:"
	smallestPiece  = 256 << 10
	coarsestTime   = 2 * time.Second
)

type elsewhere struct {
	ctx    context.Context
	worker *worker
	way    *way
	base   string
	folder string
	seen   *lastSeen
	isLast bool
}

type lastSeen struct {
	half    fs.FileInfo
	settled fs.FileInfo
	at      string
	whole   *whole
	fresh   map[string]map[string]bool
}

type whole struct {
	content []byte
	upload  servers.Upload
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
	at := elsewhere{ctx: w.ctx, worker: w, way: w.wayTo(host), base: strings.TrimSuffix(host.Guest.Folder, "/"), seen: &lastSeen{fresh: map[string]map[string]bool{}}}
	details, err := at.Lstat(".")
	if err == nil && !details.IsDir() {
		err = errNoFolder
	}
	return at, err
}

func (e elsewhere) ask(next func() (nodelink.ExplorerVisit, []byte)) (seen nodelink.ExplorerSeen, hasTried bool, err error) {
	for isAgain := false; ; isAgain = true {
		visit, content := next()
		seen, hasTried, err = e.way.ask(e.ctx, visit, content)
		if !isAway(err) {
			e.worker.isBack()
			return seen, isAgain || hasTried, knownHere(err)
		}
		if e.isLast || !e.worker.waits(e.worker.jobs.pauses.computer) {
			return seen, true, errors.Join(errSilentThere, e.ctx.Err())
		}
	}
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

func (e elsewhere) Lstat(name string) (fs.FileInfo, error) {
	known, isFresh := e.seen.fresh[e.folder]
	switch {
	case name == e.worker.partName() && e.seen.half != nil:
		return e.seen.half, nil
	case e.seen.settled != nil && e.seen.at == e.At(name):
		return e.seen.settled, nil
	case isFresh && name != "." && !known[sameName(name)]:
		return nil, fs.ErrNotExist
	default:
		return e.look(e.folder, name)
	}
}

func sameName(name string) string { return folded(norm.NFC.String(name)) }

func (e elsewhere) uses(name string) {
	if known, isFresh := e.seen.fresh[e.folder]; isFresh {
		known[sameName(name)] = true
	}
}

func (e elsewhere) LstatAt(full string) (fs.FileInfo, error) { return e.look(e.split(full)) }

func (e elsewhere) look(folder, name string) (fs.FileInfo, error) {
	seen, _, err := e.do(nodelink.ExplorerVisit{Do: nodelink.VisitLook, Folder: nodelink.ShownExplorerName(folder), Name: shownPath(name)})
	if err != nil {
		return nil, err
	}
	return glimpse{name: name, seen: seen}, nil
}

func (elsewhere) IsSame(one, other fs.FileInfo) bool { return farShelf{}.IsSame(one, other) }

func (elsewhere) IsMounted() bool { return false }

func (elsewhere) GoesOn() bool { return false }

func (elsewhere) Names() ([]string, error) { return nil, errNoSuchWork }

func (elsewhere) Read(string, fs.FileInfo, start) (io.ReadCloser, error) { return nil, errNoSuchWork }

func (e elsewhere) Close() error {
	delete(e.seen.fresh, e.folder)
	return nil
}

func (e elsewhere) Enter(name string, _ fs.FileInfo) (shelf, error) {
	e.folder = path.Join(e.folder, name)
	return e, nil
}

func (e elsewhere) Mkdir(name string) error {
	e.uses(name)
	_, hasTried, err := e.do(nodelink.ExplorerVisit{Do: nodelink.VisitMake, Folder: nodelink.ShownExplorerName(e.folder), Name: shownPath(name)})
	if hasTried && errors.Is(err, fs.ErrExist) {
		return nil
	}
	if err == nil {
		e.seen.fresh[path.Join(e.folder, name)] = map[string]bool{}
	}
	return err
}

func (e elsewhere) Dress(name string, mode fs.FileMode, changed time.Time) {
	_, _, _ = e.do(nodelink.ExplorerVisit{Do: nodelink.VisitDress, Folder: nodelink.ShownExplorerName(e.folder), Name: shownPath(name), Mode: uint32(mode), ChangedAt: changed})
}

func (e elsewhere) Settle(_, as string, replaces bool) error {
	e.uses(as)
	half, ready := e.seen.half, e.seen.whole
	e.seen.half, e.seen.whole = nil, nil
	settling := nodelink.ExplorerVisit{Do: nodelink.VisitSettle, Folder: nodelink.ShownExplorerName(e.folder), Name: shownPath(as), Replaces: replaces, IsLasting: e.worker.moves()}
	visit, content := settling, []byte(nil)
	if ready != nil {
		content = ready.content
		visit = asPiece(settling, content, 0, true, ready.upload)
	}
	seen, hasTried, err := e.ask(func() (nodelink.ExplorerVisit, []byte) { return visit, content })
	if ready != nil && err == nil && fromOlderNode(seen) {
		seen, hasTried, err = e.do(settling)
	}
	there := fs.FileInfo(glimpse{name: as, seen: seen})
	if err == nil && fromOlderNode(seen) {
		there, err = e.look(e.folder, as)
	}
	if hasTried && (errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrExist)) {
		found, problem := e.look(e.folder, as)
		if problem != nil || half == nil || !hasArrived(found, half) {
			return errors.Join(err, problem)
		}
		there, err = found, nil
	}
	if err != nil {
		return err
	}
	if half != nil && there.Size() != half.Size() {
		return errNotWhole
	}
	e.seen.settled, e.seen.at = there, e.At(as)
	return nil
}

func fromOlderNode(seen nodelink.ExplorerSeen) bool {
	return seen.Mode == 0 && seen.ChangedAt.IsZero()
}

func hasArrived(there, half fs.FileInfo) bool {
	return there.Mode().IsRegular() && there.Size() == half.Size() && there.ModTime().Sub(half.ModTime()).Abs() <= coarsestTime
}

func (e elsewhere) Remove(name string, _ bool) error { return e.RemoveAt(e.At(name)) }

func (e elsewhere) RemoveAt(full string) error {
	if path.Base(full) != e.worker.partName() {
		return errNoSuchWork
	}
	e.seen.half, e.seen.settled, e.seen.whole = nil, nil, nil
	_, _, err := e.do(nodelink.ExplorerVisit{Do: nodelink.VisitDrop})
	return err
}

func (e elsewhere) Write(name string, one servers.Upload) error {
	e.seen.half, e.seen.settled, e.seen.whole = nil, nil, nil
	buffer := make([]byte, min(one.Size+1, nodelink.LargestExplorerPiece))
	for offset := int64(0); ; {
		count, err := io.ReadFull(one.Content, buffer)
		isEnd := errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)
		if err != nil && !isEnd {
			return err
		}
		if isEnd && offset == 0 && !one.IsOnlyCopy {
			e.seen.whole = &whole{content: buffer[:count], upload: one}
			e.seen.half = glimpse{name: name, seen: nodelink.ExplorerSeen{Mode: uint32(one.Mode), SizeBytes: int64(count), ChangedAt: one.Changed}}
			return nil
		}
		seen, err := e.put(buffer[:count], offset, isEnd, one)
		if err != nil {
			return err
		}
		if isEnd && fromOlderNode(seen) {
			e.seen.half, err = e.look(e.folder, name)
			return err
		}
		if isEnd {
			e.seen.half = glimpse{name: name, seen: seen}
			return nil
		}
		offset += int64(count)
	}
}

func asPiece(visit nodelink.ExplorerVisit, content []byte, offset int64, isEnd bool, one servers.Upload) nodelink.ExplorerVisit {
	sum := sha256.Sum256(content)
	visit.Do, visit.Offset, visit.SHA256, visit.IsEnd = nodelink.VisitPut, offset, hex.EncodeToString(sum[:]), isEnd
	visit.IsLasting, visit.Mode, visit.ChangedAt = one.IsOnlyCopy, uint32(one.Mode), one.Changed
	return visit
}

func (e elsewhere) put(content []byte, offset int64, isEnd bool, one servers.Upload) (seen nodelink.ExplorerSeen, err error) {
	for isFirst := true; isFirst || len(content) > 0; isFirst = false {
		size, hasBegun := len(content), false
		seen, _, err = e.ask(func() (nodelink.ExplorerVisit, []byte) {
			if hasBegun && size > smallestPiece {
				size = max(size/2, smallestPiece)
			}
			hasBegun = true
			visit := nodelink.ExplorerVisit{Folder: nodelink.ShownExplorerName(e.folder)}
			return asPiece(visit, content[:size], offset, isEnd && size == len(content), one), content[:size]
		})
		if nodelink.HasCode(err, nodelink.CodeExplorerStale) {
			return seen, errBrokeOff
		}
		if err != nil {
			return seen, err
		}
		content, offset = content[size:], offset+int64(size)
	}
	return seen, nil
}

func (w *worker) sayGoodbye() {
	w.jobs.mutex.Lock()
	host, isNeeded := w.job.Host, !w.job.isOver || w.job.canRetry()
	w.jobs.mutex.Unlock()
	if host == nil || isNeeded {
		return
	}
	w.wayTo(*host).leave(w.ctx, w.jobs.logger)
}

func (w *way) leave(ctx context.Context, logger *slog.Logger) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleaningPatience)
	defer cancel()
	if _, err := w.throughHub(ctx, nodelink.ExplorerVisit{Guest: w.host.Guest.ID, Do: nodelink.VisitLeave}, nil); err != nil {
		logger.Debug("the other computer did not hear that a job is over", "reason", err)
	}
}
