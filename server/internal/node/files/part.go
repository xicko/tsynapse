package files

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"syscall"
)

const (
	contentMode = 0o600
	bufferSize  = 256 << 10
	flushEvery  = 64 << 20
	mostCopies  = 100
)

type part struct {
	folder   *folder
	root     *os.Root
	file     *os.File
	name     string
	digest   hash.Hash
	received int64
	dirty    int64
	owed     int64
	ended    bool
}

func (f *folder) begin(size int64) (*part, error) {
	if err := f.promise(size); err != nil {
		return nil, err
	}
	begun, err := f.create()
	if err != nil {
		f.settle(size)
		return nil, err
	}
	begun.owed = size
	return begun, nil
}

func (f *folder) create() (*part, error) {
	root, err := os.OpenRoot(f.path)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errAway, err)
	}
	name := partPrefix + rand.Text() + partSuffix
	file, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, contentMode)
	if err != nil {
		return nil, errors.Join(storageError(err), root.Close())
	}
	return &part{folder: f, root: root, file: file, name: name, digest: sha256.New()}, nil
}

func (p *part) Write(content []byte) (int, error) {
	written, err := p.file.Write(content)
	p.digest.Write(content[:written])
	p.received += int64(written)
	settled := min(int64(written), p.owed)
	p.owed -= settled
	p.folder.settle(settled)
	if err != nil {
		return written, storageError(err)
	}
	return written, p.flushSometimes(int64(written))
}

func (p *part) flushSometimes(written int64) error {
	p.dirty += written
	if p.dirty < flushEvery {
		return nil
	}
	p.dirty = 0
	if err := p.file.Sync(); err != nil {
		return storageError(err)
	}
	return nil
}

func storageError(err error) error {
	var path *fs.PathError
	if errors.As(err, &path) {
		err = path.Err
	}
	var link *os.LinkError
	if errors.As(err, &link) {
		err = link.Err
	}
	if errors.Is(err, syscall.ENOSPC) {
		return errNoRoom
	}
	return fmt.Errorf("%w: %w", errStorage, err)
}

func (p *part) copyFrom(content io.Reader) error {
	_, err := io.CopyBuffer(p, content, make([]byte, bufferSize))
	return err
}

func (p *part) keep(name, sum string) error {
	if hex.EncodeToString(p.digest.Sum(nil)) != sum {
		return errDamaged
	}
	if err := p.file.Sync(); err != nil {
		return storageError(err)
	}
	if err := p.file.Close(); err != nil {
		return storageError(err)
	}
	if err := p.place(name); err != nil {
		return storageError(err)
	}
	p.end()
	return nil
}

func (p *part) place(name string) error {
	var failure error
	for _, wanted := range safeNames(name) {
		if failure = p.placeAs(wanted); failure == nil {
			return nil
		}
	}
	return failure
}

func (p *part) placeAs(name string) error {
	for number := 1; number <= mostCopies; number++ {
		if err := p.claim(numbered(name, number)); !errors.Is(err, fs.ErrExist) {
			return err
		}
	}
	return p.claim(labelled(name, rand.Text()))
}

func (p *part) claim(free string) error {
	reserved, err := p.root.OpenFile(free, os.O_CREATE|os.O_EXCL|os.O_WRONLY, contentMode)
	if err != nil {
		return err
	}
	if err := errors.Join(reserved.Close(), p.root.Rename(p.name, free)); err != nil {
		return errors.Join(err, p.root.Remove(free))
	}
	return nil
}

func (p *part) drop() error {
	if p.ended {
		return nil
	}
	defer p.end()
	_ = p.file.Close()
	if err := p.root.Remove(p.name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove an unfinished file: %w", err)
	}
	return nil
}

func (p *part) end() {
	p.ended = true
	p.folder.settle(p.owed)
	p.owed = 0
	_ = p.root.Close()
}
