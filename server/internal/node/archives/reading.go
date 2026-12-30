package archives

import (
	"archive/tar"
	"archive/zip"
	"compress/flate"
	"compress/gzip"
	"context"
	"errors"
	"hash"
	"hash/crc32"
	"io"
)

const (
	jumpBytes = 16 << 10
	tailBytes = 64 << 10
	mostAhead = 1 << 20
	skipBytes = 1 << 20
)

type window struct {
	ctx     context.Context
	file    File
	mayRead int64
	start   int64
	ahead   int64
	content []byte
}

func newWindow(ctx context.Context, file File, mayRead int64) *window {
	return &window{ctx: ctx, file: file, mayRead: mayRead}
}

func (w *window) ReadAt(into []byte, offset int64) (int, error) {
	if offset < 0 {
		return 0, ErrDamaged
	}
	count := 0
	for count < len(into) {
		at := offset + int64(count)
		if at >= w.file.Size() {
			return count, io.EOF
		}
		if at < w.start || at >= w.start+int64(len(w.content)) {
			if err := w.fetch(at); err != nil {
				return count, err
			}
		}
		count += copy(into[count:], w.content[at-w.start:])
	}
	return count, nil
}

func (w *window) fetch(at int64) error {
	if err := w.ctx.Err(); err != nil {
		return err
	}
	size := w.file.Size()
	goesOn := len(w.content) > 0 && at == w.start+int64(len(w.content))
	if goesOn {
		w.ahead = min(2*w.ahead, mostAhead)
	} else {
		w.ahead = jumpBytes
	}
	length := min(w.ahead, size-at)
	if !goesOn && size-at <= tailBytes {
		at = max(size-tailBytes, 0)
		length = size - at
	}
	if w.mayRead < length {
		return ErrLarge
	}
	w.mayRead -= length
	content := make([]byte, length)
	if _, err := (parts{w.file}).ReadAt(content, at); err != nil {
		return err
	}
	w.start, w.content = at, content
	return nil
}

type parts struct{ File }

func (p parts) ReadAt(into []byte, offset int64) (int, error) {
	part, err := p.Part(offset, int64(len(into)))
	if err != nil {
		return 0, err
	}
	defer func() { _ = part.Close() }()
	return io.ReadFull(part, into)
}

type attentive struct {
	io.Reader

	ctx context.Context
}

func (a attentive) Read(into []byte) (int, error) {
	if err := a.ctx.Err(); err != nil {
		return 0, err
	}
	return a.Reader.Read(into)
}

func skip(ctx context.Context, content io.Reader, count int64) error {
	if count <= 0 {
		return nil
	}
	skipped, err := io.CopyBuffer(struct{ io.Writer }{io.Discard}, io.LimitReader(attentive{ctx: ctx, Reader: content}, count), make([]byte, min(count, skipBytes)))
	if err == nil && skipped < count {
		err = io.ErrUnexpectedEOF
	}
	return err
}

type checked struct {
	io.ReadCloser

	left int64
	sum  hash.Hash32
	want *uint32
}

func whole(content io.ReadCloser, length int64, check *uint32) io.ReadCloser {
	return &checked{ReadCloser: content, left: length, sum: crc32.NewIEEE(), want: check}
}

func (c *checked) Read(into []byte) (int, error) {
	if c.left == 0 {
		return 0, io.EOF
	}
	count, err := c.ReadCloser.Read(into[:min(int64(len(into)), c.left)])
	c.left -= int64(count)
	if c.want != nil {
		_, _ = c.sum.Write(into[:count])
	}
	switch {
	case c.left == 0 && c.want != nil && c.sum.Sum32() != *c.want:
		return count, ErrDamaged
	case c.left == 0:
		return count, nil
	case errors.Is(err, io.EOF):
		return count, ErrDamaged
	}
	return count, asDamage(err)
}

func asDamage(err error) error {
	if err == nil {
		return nil
	}
	if _, isCorrupt := errors.AsType[flate.CorruptInputError](err); isCorrupt {
		return ErrDamaged
	}
	for _, one := range []error{zip.ErrFormat, zip.ErrChecksum, tar.ErrHeader, tar.ErrFieldTooLong, gzip.ErrHeader, gzip.ErrChecksum, io.EOF, io.ErrUnexpectedEOF} {
		if errors.Is(err, one) {
			return ErrDamaged
		}
	}
	return err
}
