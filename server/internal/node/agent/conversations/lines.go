package conversations

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const (
	readAtOnce  = 256 << 10
	longestLine = 8 << 20
)

type lines struct {
	source *bufio.Reader
	at     int64
	long   []byte
	skips  func(start []byte) bool
}

func open(file kept, at int64) (*os.File, error) {
	opened, err := os.OpenInRoot(filepath.Dir(file.path), filepath.Base(file.path))
	if err != nil {
		return nil, err
	}
	if _, err := opened.Seek(at, io.SeekStart); err != nil {
		_ = opened.Close()
		return nil, err
	}
	return opened, nil
}

func newLines(source io.Reader, at int64, skips func(start []byte) bool) *lines {
	return &lines{source: bufio.NewReaderSize(source, readAtOnce), at: at, skips: skips}
}

func (l *lines) moveTo(source io.ReadSeeker, at int64) error {
	if _, err := source.Seek(at, io.SeekStart); err != nil {
		return err
	}
	l.source.Reset(source)
	l.at = at
	return nil
}

func (l *lines) next() (at int64, line []byte, err error) {
	at = l.at
	line, err = l.source.ReadSlice('\n')
	l.at += int64(len(line))
	isSkipped := l.skips(line)
	if errors.Is(err, bufio.ErrBufferFull) {
		l.long = append(l.long[:0], line...)
		for errors.Is(err, bufio.ErrBufferFull) {
			line, err = l.source.ReadSlice('\n')
			l.at += int64(len(line))
			isSkipped = isSkipped || len(l.long)+len(line) > longestLine
			if !isSkipped {
				l.long = append(l.long, line...)
			}
		}
		line = l.long
	}
	if err != nil && !errors.Is(err, io.EOF) {
		return at, nil, fmt.Errorf("read a conversation: %w", err)
	}
	if err != nil || isSkipped {
		return at, nil, err
	}
	return at, line, nil
}

func (l *lines) each(ctx context.Context, take func(at int64, line []byte) bool) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		at, line, err := l.next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if len(line) > 0 && !take(at, line) {
			return nil
		}
	}
}

func (l *lines) toNextLine() error {
	for {
		rest, err := l.source.ReadSlice('\n')
		l.at += int64(len(rest))
		if !errors.Is(err, bufio.ErrBufferFull) {
			return err
		}
	}
}

func hasKind(start []byte, kinds ...string) bool {
	for _, kind := range kinds {
		if bytes.HasPrefix(start, []byte(`{"type":"`+kind+`"`)) {
			return true
		}
	}
	return false
}
