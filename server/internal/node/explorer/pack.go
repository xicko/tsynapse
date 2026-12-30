package explorer

import (
	"archive/zip"
	"bufio"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/filename"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	packedKey  = "zip"
	sniffed    = 512
	mostClaims = 5
)

var packedAlready = []string{
	"image/jpeg", "image/png", "image/gif", "image/webp", "video/mp4", "video/webm", "audio/mpeg", "application/ogg",
	"application/zip", "application/x-gzip", "application/x-rar-compressed", "font/woff", "font/woff2",
}

type pack struct {
	*worker

	archive *zip.Writer
	tops    map[string]bool
}

func (w *worker) pack() {
	into, err := w.openDiskTarget()
	if err != nil {
		w.fail(w.job.To.Path, err)
		return
	}
	defer func() { _ = into.Close() }()
	if err := w.recall(into); err != nil {
		w.fail("", err)
		return
	}
	if _, isMade := w.done[packedKey]; isMade {
		return
	}
	w.change(func(told *job) { told.DoneFiles, told.DoneBytes, told.Problems, told.ProblemCount = 0, 0, nil, 0 })
	w.countFirst()
	if w.mustStop() {
		return
	}
	if err := w.packInto(into); err != nil {
		w.isBroken = true
		w.fail(w.job.Name, err)
	}
}

func (w *worker) packInto(into onDisk) (err error) {
	part := w.partName()
	if err := w.announcePart(into.At(part)); err != nil {
		return err
	}
	file, err := into.Root.OpenFile(part, os.O_CREATE|os.O_EXCL|os.O_WRONLY, partMode)
	if err != nil {
		return err
	}
	isKept := false
	defer func() {
		if !isKept {
			err = errors.Join(err, removed(into, part))
		}
	}()
	slow := bufio.NewWriterSize(file, copyBuffer)
	packs := pack{worker: w, archive: zip.NewWriter(slow), tops: map[string]bool{}}
	for _, item := range w.items {
		if w.mustStop() {
			break
		}
		packs.add(item)
	}
	if err := errors.Join(packs.archive.Close(), slow.Flush(), file.Close()); err != nil {
		return err
	}
	files, isEmpty := w.packed()
	name, isName := nodelink.ExplorerPathOnDisk(w.job.Name)
	if w.mustStop() || isEmpty {
		return nil
	}
	if !isName {
		return errBadName
	}
	as, err := w.settleUnder(into, part, name)
	if err != nil {
		return err
	}
	isKept = true
	made, err := into.Lstat(as)
	if err != nil {
		return err
	}
	w.remember(step{Kind: stepCopied, Key: packedKey, Path: nodelink.ShownExplorerName(as), To: into.At(as), Files: files, Bytes: made.Size(), ChangedAt: made.ModTime()})
	return nil
}

func (w *worker) packed() (files int64, isEmpty bool) {
	w.jobs.mutex.Lock()
	defer w.jobs.mutex.Unlock()
	return w.job.DoneFiles, w.job.ProblemCount > 0 && w.job.DoneFiles == 0
}

func (w *worker) settleUnder(into onDisk, part, name string) (as string, err error) {
	details, err := into.Lstat(part)
	if err != nil {
		return "", err
	}
	for range mostClaims {
		as = name
		if _, err := into.Lstat(as); err == nil {
			if as, err = w.freeName(load{stop: stop{name: name}, details: details, into: into}); err != nil {
				return "", err
			}
		}
		if err = into.Settle(part, as, false); !errors.Is(err, fs.ErrExist) {
			break
		}
	}
	return as, asNewName(err)
}

func (p pack) add(item chosen) {
	at, isThere := p.open(item, false)
	if !isThere {
		return
	}
	defer func() { _ = at.folder.Close() }()
	details, err := at.folder.Lstat(at.name)
	if err != nil {
		p.fail(item.Path, err)
		return
	}
	top := p.topFor(at.name, details.IsDir())
	inside := func(at stop) (string, error) {
		below, isPath := nodelink.ExplorerPathOnDisk(strings.TrimPrefix(strings.TrimPrefix(at.path, item.Path), "/"))
		if !isPath {
			return "", errBadName
		}
		return path.Join(top, below), nil
	}
	p.visit(at, errand{
		file: func(at stop, details fs.FileInfo) error {
			if at.name == p.partName() {
				return nil
			}
			name, err := inside(at)
			if err != nil {
				return err
			}
			return p.addFile(at, name, details)
		},
		entered: func(at stop, details fs.FileInfo) error {
			name, err := inside(at)
			if err != nil {
				return err
			}
			_, err = p.begin(name+"/", zip.Store, details)
			return err
		},
	})
}

func (p pack) topFor(name string, isFolder bool) string {
	numbered := filename.Numbered
	if isFolder {
		numbered = filename.NumberedFolder
	}
	for number := 1; ; number++ {
		top := numbered(name, number)
		if key := strings.ToLower(top); !p.tops[key] {
			p.tops[key] = true
			return top
		}
	}
}

func (p pack) begin(name string, method uint16, details fs.FileInfo) (io.Writer, error) {
	header, err := zip.FileInfoHeader(details)
	if err != nil {
		return nil, err
	}
	header.Name, header.Method = name, method
	entry, err := p.archive.CreateHeader(header)
	p.isBroken = p.isBroken || err != nil
	return entry, err
}

func (p pack) addFile(at stop, name string, details fs.FileInfo) error {
	switch mode := details.Mode(); {
	case mode.Type() == fs.ModeSymlink:
		return p.addLink(at, name, details)
	case !mode.IsRegular():
		return errNoFile
	}
	file, err := at.folder.Read(at.name, details, start{})
	if err != nil {
		return err
	}
	content := bufio.NewReaderSize(file, copyBuffer)
	start, err := content.Peek(sniffed)
	if err != nil && !errors.Is(err, io.EOF) {
		return errors.Join(err, file.Close())
	}
	entry, err := p.begin(name, methodFor(start), details)
	if err == nil {
		err = p.fillEntry(entry, content, at, details)
	}
	closed := file.Close()
	if err != nil {
		return errors.Join(err, closed)
	}
	p.did(at.name, 1, 0)
	return nil
}

func (p pack) fillEntry(entry io.Writer, content io.Reader, at stop, details fs.FileInfo) error {
	written, err := p.pour(content, entry)
	if _, isFar := at.folder.(farShelf); err == nil && isFar && written != details.Size() {
		err = errNotWhole
	}
	p.isBroken = p.isBroken || err != nil
	return err
}

func methodFor(start []byte) uint16 {
	if slices.Contains(packedAlready, http.DetectContentType(start)) {
		return zip.Store
	}
	return zip.Deflate
}

func (p pack) addLink(at stop, name string, details fs.FileInfo) error {
	folder, isHere := at.folder.(onDisk)
	if !isHere {
		return errNoLink
	}
	target, err := folder.Root.Readlink(at.name)
	if err != nil {
		return err
	}
	entry, err := p.begin(name, zip.Store, details)
	if err != nil {
		return err
	}
	if _, err := io.WriteString(entry, target); err != nil {
		p.isBroken = true
		return err
	}
	p.did(at.name, 1, 0)
	return nil
}
