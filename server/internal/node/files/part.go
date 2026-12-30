package files

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/xicko/tsynapse/server/internal/filename"
)

const (
	contentMode = 0o600
	bufferSize  = 256 << 10
	flushEvery  = 64 << 20
	mostCopies  = 100
)

type resumableHash interface {
	hash.Hash
	encoding.BinaryMarshaler
	encoding.BinaryUnmarshaler
}

type part struct {
	transfer
	ledger   *ledger
	root     *os.Root
	file     *os.File
	name     string
	digest   resumableHash
	received int64
	dirty    int64
	owed     int64
	ended    bool
	tell     func(received int64)
}

func newDigest(state []byte) (resumableHash, error) {
	digest, resumable := sha256.New().(resumableHash)
	if !resumable {
		return nil, errors.New("the hash of the file cannot be continued")
	}
	if len(state) == 0 {
		return digest, nil
	}
	if err := digest.UnmarshalBinary(state); err != nil {
		return nil, fmt.Errorf("%w: %w", errUnusable, err)
	}
	return digest, nil
}

func (l *ledger) begin(wanted transfer) (*part, error) {
	return l.start(wanted, record{Part: l.folder.newPart()}, os.O_CREATE|os.O_EXCL)
}

func (l *ledger) resume(ctx context.Context, known record, wanted transfer) (*part, error) {
	untouched, err := l.isUntouched(known)
	if err != nil {
		return nil, err
	}
	resumed, err := l.start(wanted, known, 0)
	if err != nil || untouched {
		return resumed, err
	}
	l.logger.Info("read an unfinished file again", "bytes", known.Offset)
	if err := resumed.reread(ctx, known.HashState); err != nil {
		_ = resumed.close()
		resumed.letGo()
		return nil, err
	}
	return resumed, nil
}

func (p *part) reread(ctx context.Context, state []byte) error {
	digest, err := newDigest(nil)
	if err != nil {
		return err
	}
	if _, err := p.file.Seek(0, io.SeekStart); err != nil {
		return storageError(err)
	}
	content := patientReader{ctx: ctx, content: io.LimitReader(p.file, p.received)}
	_, err = io.CopyBuffer(digest, content, make([]byte, bufferSize))
	if ctx.Err() != nil {
		return ctx.Err()
	}
	found, problem := digest.MarshalBinary()
	if err := errors.Join(err, problem); err != nil {
		return fmt.Errorf("%w: %w", errUnusable, err)
	}
	if !bytes.Equal(found, state) {
		return errUnusable
	}
	return nil
}

type patientReader struct {
	ctx     context.Context
	content io.Reader
}

func (r patientReader) Read(target []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.content.Read(target)
}

func (l *ledger) start(wanted transfer, from record, how int) (*part, error) {
	digest, err := newDigest(from.HashState)
	if err != nil {
		return nil, err
	}
	rest := wanted.sizeBytes - from.Offset
	if err := l.makeRoom(wanted, rest); err != nil {
		return nil, err
	}
	if err := l.folder.promise(rest); err != nil {
		return nil, err
	}
	root, file, err := l.folder.open(from.Part, how, from.Offset)
	if err != nil {
		l.folder.settle(rest)
		return nil, err
	}
	return &part{
		transfer: wanted,
		ledger:   l,
		root:     root,
		file:     file,
		name:     from.Part,
		digest:   digest,
		received: from.Offset,
		owed:     rest,
	}, nil
}

func (p *part) Write(content []byte) (int, error) {
	written, err := p.file.Write(content)
	digest := hash.Hash(p.digest)
	digest.Write(content[:written])
	p.received += int64(written)
	settled := min(int64(written), p.owed)
	p.owed -= settled
	p.ledger.folder.settle(settled)
	if p.tell != nil {
		p.tell(p.received)
	}
	if err != nil {
		return written, storageError(err)
	}
	return written, p.flushSometimes(int64(written))
}

func (p *part) flushSometimes(written int64) error {
	p.dirty += written
	if p.dirty < p.ledger.folder.flushEvery {
		return nil
	}
	return p.flush()
}

func (p *part) flush() error {
	if err := p.file.Sync(); err != nil {
		return storageError(err)
	}
	p.dirty = 0
	p.remember()
	return nil
}

func (p *part) remember() {
	state, err := p.digest.MarshalBinary()
	if err != nil {
		p.ledger.warnUnless(err)
		return
	}
	found, err := p.root.Lstat(p.name)
	if err != nil {
		p.ledger.warnUnless(err)
		return
	}
	p.ledger.remember(record{
		Key:       p.key,
		SHA256:    p.sum,
		SizeBytes: p.sizeBytes,
		Direct:    p.direct != nil,
		Part:      p.name,
		Offset:    p.received,
		HashState: state,
		ChangedAt: found.ModTime().UTC(),
	})
}

func storageError(err error) error {
	if path, ok := errors.AsType[*fs.PathError](err); ok {
		err = path.Err
	}
	if link, ok := errors.AsType[*os.LinkError](err); ok {
		err = link.Err
	}
	if errors.Is(err, syscall.ENOSPC) {
		return errNoRoom
	}
	return fmt.Errorf("%w: %w", errStorage, err)
}

func (p *part) copyFrom(content io.Reader) error {
	p.ledger.folder.arriving.Add(1)
	defer p.ledger.folder.arriving.Add(-1)
	_, err := io.CopyBuffer(p, content, make([]byte, bufferSize))
	return err
}

func (p *part) keep(name string) (string, error) {
	if hex.EncodeToString(p.digest.Sum(nil)) != p.sum {
		return "", errDamaged
	}
	if err := p.file.Sync(); err != nil {
		return "", storageError(err)
	}
	if err := p.close(); err != nil {
		return "", storageError(err)
	}
	if p.ledger.isOnShelf(p.transfer, name) {
		return name, p.drop()
	}
	p.keepTime()
	given, err := p.putAway(name)
	if err != nil {
		return "", storageError(err)
	}
	p.ledger.finish(p.transfer)
	p.end()
	return given, nil
}

func (p *part) close() error {
	if p.file == nil {
		return nil
	}
	err := p.file.Close()
	p.file = nil
	return err
}

func (p *part) putAway(name string) (given string, failure error) {
	directory, err := p.directory()
	if err != nil {
		return "", err
	}
	for _, wanted := range filename.Candidates(name) {
		if given, failure = p.putAwayAs(directory, wanted); failure == nil {
			return given, nil
		}
	}
	return "", failure
}

func (p *part) putAwayAs(directory, name string) (string, error) {
	for number := 1; number <= mostCopies; number++ {
		given := filename.Numbered(name, number)
		if err := p.claim(filepath.Join(directory, given)); !errors.Is(err, fs.ErrExist) {
			return given, err
		}
	}
	given := filename.Labelled(name, rand.Text())
	return given, p.claim(filepath.Join(directory, given))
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

func (p *part) giveUp(reason error) error {
	if errors.Is(reason, errStorage) || errors.Is(reason, errAway) {
		return p.pause()
	}
	return p.drop()
}

func (p *part) pause() error {
	if p.ended {
		return nil
	}
	if p.received == 0 {
		return p.drop()
	}
	var err error
	if p.file != nil {
		err = errors.Join(p.file.Sync(), p.close())
	}
	if err == nil {
		p.remember()
	}
	if !p.ledger.knowsPart(p.key, p.name) {
		return errors.Join(err, p.drop())
	}
	p.end()
	return err
}

func (p *part) drop() error {
	if p.ended {
		return nil
	}
	defer p.end()
	_ = p.close()
	p.ledger.forget(p.key)
	p.ledger.forgetSaved(p.key)
	if err := p.root.Remove(p.name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove an unfinished file: %w", err)
	}
	return nil
}

func (p *part) end() {
	p.letGo()
	p.ledger.release(p.key)
}

func (p *part) letGo() {
	p.ended = true
	p.ledger.folder.settle(p.owed)
	p.owed = 0
	_ = p.root.Close()
}
