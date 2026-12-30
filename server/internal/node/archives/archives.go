package archives

import (
	"archive/zip"
	"context"
	"errors"
	"io"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type Kind int

const (
	None Kind = iota
	Zip
	Tar
	GzippedTar
)

const (
	MostEntries = 200_000

	mostListBytes = 32 << 20
	mostLetters   = 32 << 20
	plainlyLarge  = 1 << 30
	mostGrowth    = 200
	unlimited     = math.MaxInt64
)

var (
	ErrDamaged  = nodelink.Errorf(nodelink.CodeExplorerDamaged, "it is damaged, or it is another kind of file")
	ErrLocked   = nodelink.Errorf(nodelink.CodeExplorerLocked, "it is locked with a password")
	ErrLarge    = nodelink.Errorf(nodelink.CodeExplorerTooLarge, "it has too many entries to show here")
	ErrOtherWay = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "it is packed in a way that this computer does not know")
	ErrGrows    = nodelink.Errorf(nodelink.CodeExplorerTooLarge, "it would become more than %d times as large, so it stays packed", mostGrowth)
	ErrLeadsOut = nodelink.Errorf(nodelink.CodeExplorerDenied, "its name leads out of the folder")
	ErrBadName  = nodelink.Errorf(nodelink.CodeExplorerBadName, "its name is too long, or too many folders are inside each other")
	ErrTwice    = nodelink.Errorf(nodelink.CodeExplorerExists, "this name is in the archive twice")
	ErrNoNames  = nodelink.Errorf(nodelink.CodeExplorerDamaged, "none of the names in it can be used here, so there is nothing to show")
	ErrLink     = nodelink.Errorf(nodelink.CodeExplorerDenied, "a link in an archive can lead anywhere, so it was left out")
	ErrNoFile   = nodelink.Errorf(nodelink.CodeExplorerUnsupported, "it is not a file that can be read")
)

var endings = []struct {
	ending string
	kind   Kind
}{{".zip", Zip}, {".tar", Tar}, {".tar.gz", GzippedTar}, {".tgz", GzippedTar}}

func KindOf(name string) Kind {
	_, kind := split(name)
	return kind
}

func WithoutEnding(name string) string {
	stem, _ := split(name)
	return stem
}

func split(name string) (stem string, kind Kind) {
	for _, one := range endings {
		if end := len(name) - len(one.ending); end > 0 && strings.EqualFold(name[end:], one.ending) {
			return name[:end], one.kind
		}
	}
	return name, None
}

func Grows(unpacked, packed int64) bool {
	return unpacked > plainlyLarge && unpacked/max(packed, 1) > mostGrowth
}

type File interface {
	io.Closer

	Size() int64
	Part(offset, length int64) (io.ReadCloser, error)
}

type Opener func(ctx context.Context) (File, error)

type LeftOut struct {
	Name string
	Why  error
}

type Archive struct {
	tree

	kind  Kind
	list  *borrowed
	files int64
	bytes int64

	mutex  sync.Mutex
	parked *stream
	forget *time.Timer
}

func Read(ctx context.Context, kind Kind, open Opener) (*Archive, error) {
	file, err := open(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	made := &Archive{tree: newTree(), kind: kind}
	switch kind {
	case Zip:
		err = made.readZip(ctx, file)
	case Tar:
		err = made.readTar(ctx, file)
	case GzippedTar:
		err = made.readGzippedTar(ctx, file)
	default:
		err = ErrOtherWay
	}
	if err == nil && len(made.root.children) == 0 && len(made.leftOut) > 0 {
		err = ErrNoNames
	}
	if err != nil {
		return nil, asDamage(err)
	}
	made.sum()
	return made, nil
}

func (a *Archive) sum() {
	for _, one := range a.all {
		if !one.IsDir() {
			a.files++
		}
		if one.mode.IsRegular() {
			a.bytes += min(one.size, unlimited-a.bytes)
		}
	}
}

func (a *Archive) Find(path string) (*Entry, bool) {
	if path == "" {
		return a.root, true
	}
	found, isThere := a.all[path]
	return found, isThere
}

func (a *Archive) Count() (files, bytes int64) { return a.files, a.bytes }

func (a *Archive) Entries() int { return len(a.all) }

func (a *Archive) LeftOut() []LeftOut { return a.leftOut }

func (a *Archive) NotShown() (count int, why error) {
	for index, one := range a.leftOut {
		if index > 0 && !errors.Is(one.Why, why) {
			return len(a.leftOut), nil
		}
		why = one.Why
	}
	return len(a.leftOut), why
}

func (a *Archive) IsReadInOrder() bool { return a.kind == GzippedTar }

func (a *Archive) Open(ctx context.Context, open Opener, one *Entry, offset, length int64) (io.ReadCloser, error) {
	switch {
	case !one.mode.IsRegular() || offset < 0 || length < 0 || offset > one.size || length > one.size-offset:
		return nil, ErrNoFile
	case one.problem != nil:
		return nil, one.problem
	case a.kind == GzippedTar:
		return a.openInOrder(ctx, open, one, offset, length)
	}
	file, err := open(ctx)
	if err != nil {
		return nil, err
	}
	content, err := a.content(ctx, file, one, offset, length)
	if err != nil {
		_ = file.Close()
		return nil, asDamage(err)
	}
	return &opened{Reader: content, part: content, file: file}, nil
}

func (a *Archive) content(ctx context.Context, file File, one *Entry, offset, length int64) (io.ReadCloser, error) {
	if a.kind == Zip {
		return a.openZipped(ctx, file, one, offset, length)
	}
	part, err := file.Part(one.offset+offset, length)
	if err != nil {
		return nil, err
	}
	return whole(part, length, nil), nil
}

func (a *Archive) Start(ctx context.Context, open Opener, one *Entry, length int64) ([]byte, error) {
	length = min(length, one.size)
	if a.kind == GzippedTar && one.mode.IsRegular() && one.problem == nil {
		return a.peek(ctx, open, one, length)
	}
	content, err := a.Open(ctx, open, one, 0, length)
	if err != nil {
		return nil, err
	}
	defer func() { _ = content.Close() }()
	return io.ReadAll(content)
}

type opened struct {
	io.Reader

	part io.Closer
	file io.Closer
}

func (o *opened) Close() error {
	err := o.part.Close()
	if closed := o.file.Close(); err == nil {
		err = closed
	}
	return err
}

type borrowed struct {
	mutex sync.Mutex
	from  io.ReaderAt
}

func (b *borrowed) ReadAt(into []byte, offset int64) (int, error) {
	return b.from.ReadAt(into, offset)
}

func (b *borrowed) placeOf(file File, one *zip.File) (int64, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.from = parts{file}
	defer func() { b.from = nil }()
	return one.DataOffset()
}
