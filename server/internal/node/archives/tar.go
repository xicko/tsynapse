package archives

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"io/fs"
	"strings"
	"time"
)

const (
	streamAhead = 256 << 10
	parkedFor   = 10 * time.Second
	sparseWords = "GNU.sparse."
)

func (a *Archive) readTar(ctx context.Context, file File) error {
	from := io.NewSectionReader(newWindow(ctx, file, unlimited), 0, file.Size())
	return a.readEntries(tar.NewReader(from), func() (int64, error) { return from.Seek(0, io.SeekCurrent) })
}

func (a *Archive) readGzippedTar(ctx context.Context, file File) error {
	from, err := newStream(file)
	if err != nil {
		return err
	}
	defer func() { _ = from.part.Close() }()
	return a.readEntries(tar.NewReader(attentive{ctx: ctx, Reader: from}), func() (int64, error) { return from.position, nil })
}

func (a *Archive) readEntries(from *tar.Reader, position func() (int64, error)) error {
	for {
		header, err := from.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil && !errors.Is(err, tar.ErrInsecurePath) {
			return err
		}
		if header.Typeflag == tar.TypeXGlobalHeader {
			continue
		}
		entry := a.tarEntry(header)
		if entry.offset == 0 {
			if entry.offset, err = position(); err != nil {
				return err
			}
		}
		if err := a.add(header.Name, entry); err != nil {
			return err
		}
	}
}

func (a *Archive) tarEntry(header *tar.Header) *Entry {
	entry := &Entry{mode: modeOf(header.FileInfo().Mode()), changed: timeOf(header.ModTime), target: header.Linkname}
	if header.Typeflag == tar.TypeLink {
		return a.sameAs(header, entry)
	}
	if entry.mode.IsRegular() {
		entry.size = header.Size
		if isSparse(header) {
			entry.problem = ErrOtherWay
		}
	}
	return entry
}

func (a *Archive) sameAs(header *tar.Header, entry *Entry) *Entry {
	full, err := inside(header.Linkname)
	if known, isThere := a.all[full]; err == nil && isThere && known.mode.IsRegular() {
		entry.mode, entry.size, entry.problem, entry.place, entry.target = modeOf(known.mode), known.size, known.problem, known.place, ""
		return entry
	}
	entry.mode = fs.ModeSymlink | fs.ModePerm
	return entry
}

func isSparse(header *tar.Header) bool {
	if header.Typeflag == tar.TypeGNUSparse {
		return true
	}
	for key := range header.PAXRecords {
		if strings.HasPrefix(key, sparseWords) {
			return true
		}
	}
	return false
}

type stream struct {
	part     io.Closer
	file     io.Closer
	ahead    *bufio.Reader
	position int64
	isBroken bool
}

func newStream(file File) (*stream, error) {
	part, err := file.Part(0, file.Size())
	if err != nil {
		return nil, err
	}
	content, err := gzip.NewReader(bufio.NewReaderSize(part, streamAhead))
	if err != nil {
		_ = part.Close()
		return nil, err
	}
	return &stream{part: part, file: file, ahead: bufio.NewReader(content)}, nil
}

func (s *stream) Read(into []byte) (int, error) {
	count, err := s.ahead.Read(into)
	s.position += int64(count)
	s.isBroken = s.isBroken || err != nil
	return count, err
}

func (s *stream) close() {
	_ = s.part.Close()
	_ = s.file.Close()
}

func (a *Archive) streamAt(ctx context.Context, open Opener, offset int64) (*stream, error) {
	known := a.unpark(offset)
	if known == nil {
		file, err := open(ctx)
		if err != nil {
			return nil, err
		}
		if known, err = newStream(file); err != nil {
			_ = file.Close()
			return nil, asDamage(err)
		}
	}
	if err := skip(ctx, known, offset-known.position); err != nil {
		known.close()
		return nil, asDamage(err)
	}
	return known, nil
}

func (a *Archive) unpark(offset int64) *stream {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	known := a.parked
	if known == nil || known.position > offset {
		return nil
	}
	a.forget.Stop()
	a.parked = nil
	return known
}

func (a *Archive) park(one *stream) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if a.parked != nil {
		a.forget.Stop()
		a.parked.close()
	}
	a.parked = one
	a.forget = time.AfterFunc(parkedFor, func() { a.drop(one) })
}

func (a *Archive) drop(one *stream) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if a.parked == one {
		a.parked = nil
		one.close()
	}
}

func (a *Archive) peek(ctx context.Context, open Opener, one *Entry, length int64) ([]byte, error) {
	from, err := a.streamAt(ctx, open, one.offset)
	if err != nil {
		return nil, err
	}
	start, err := from.ahead.Peek(int(length))
	if err != nil {
		from.close()
		return nil, asDamage(err)
	}
	copied := append([]byte(nil), start...)
	a.park(from)
	return copied, nil
}

func (a *Archive) openInOrder(ctx context.Context, open Opener, one *Entry, offset, length int64) (io.ReadCloser, error) {
	from, err := a.streamAt(ctx, open, one.offset+offset)
	if err != nil {
		return nil, err
	}
	return whole(both{Reader: from, Closer: parking{archive: a, stream: from}}, length, nil), nil
}

type parking struct {
	archive *Archive
	stream  *stream
}

func (p parking) Close() error {
	if p.stream.isBroken {
		p.stream.close()
		return nil
	}
	p.archive.park(p.stream)
	return nil
}
