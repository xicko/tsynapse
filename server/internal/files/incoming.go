package files

import (
	"context"
	"errors"
	"fmt"
	"hash"
	"io"
	"mime"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/deadline"
)

const (
	bufferSize  = 256 << 10
	restTimeout = 5 * time.Second
)

var errChunkTooLong = errors.New("the chunk is longer than allowed")

type incoming struct {
	reader          io.Reader
	length          int64
	contentType     string
	settled         bool
	ear             *ear
	setReadDeadline func(time.Time) error
	closeConnection func()
}

func incomingFrom(ctx huma.Context) *incoming {
	chunk := &incoming{
		reader:          ctx.BodyReader(),
		length:          -1,
		contentType:     ctx.Header("Content-Type"),
		ear:             &ear{},
		setReadDeadline: ctx.SetReadDeadline,
		closeConnection: func() { ctx.SetHeader("Connection", "close") },
	}
	if chunk.reader == nil || chunk.reader == http.NoBody {
		chunk.reader = http.NoBody
		chunk.settled = true
	}
	if length, err := strconv.ParseInt(ctx.Header("Content-Length"), 10, 64); err == nil {
		chunk.length = length
	}
	return chunk
}

func (c *incoming) hurryRest() {
	if !c.settled {
		_ = c.setReadDeadline(time.Now().Add(restTimeout))
	}
}

func (c *incoming) dropRest() {
	if !c.settled {
		_ = c.setReadDeadline(deadline.Past)
		c.closeConnection()
	}
}

func (c *incoming) checkType() error {
	if c.contentType == "" {
		return nil
	}
	if mediaType, _, err := mime.ParseMediaType(c.contentType); err != nil || mediaType != chunkType {
		return errWrongType
	}
	return nil
}

func (c *incoming) atMost(allowed int64) int64 {
	if c.length >= 0 {
		return min(c.length, allowed)
	}
	return allowed
}

type transfer struct {
	written  int64
	received error
}

func (c *incoming) copyTo(ctx context.Context, file *os.File, digest hash.Hash, allowed int64, idle time.Duration) (transfer, error) {
	reader, stop := c.guarded(ctx, idle)
	defer stop()
	var copied transfer
	buffer := make([]byte, bufferSize)
	for copied.written < allowed {
		count, err := reader.Read(buffer[:min(bufferSize, allowed-copied.written)])
		if count > 0 {
			if _, err := file.Write(buffer[:count]); err != nil {
				return copied, fmt.Errorf("write the chunk: %w", err)
			}
			digest.Write(buffer[:count])
			copied.written += int64(count)
		}
		if errors.Is(err, io.EOF) {
			return copied, nil
		}
		if err != nil {
			copied.received = err
			return copied, nil
		}
	}
	if !atEnd(reader) {
		return copied, errChunkTooLong
	}
	return copied, nil
}

func atEnd(reader io.Reader) bool {
	count, _ := io.ReadFull(reader, make([]byte, 1))
	return count == 0
}

func (c *incoming) guarded(ctx context.Context, idle time.Duration) (io.Reader, func()) {
	reader := &impatientReader{ctx: ctx, chunk: c, idle: idle}
	release := deadline.WhenDone(ctx, func() { _ = c.setReadDeadline(deadline.Past) })
	return reader, func() {
		if release() && !reader.broken {
			_ = c.setReadDeadline(time.Time{})
			return
		}
		c.settled = true
		c.closeConnection()
	}
}

type impatientReader struct {
	ctx    context.Context
	chunk  *incoming
	idle   time.Duration
	broken bool
}

func (r *impatientReader) Read(target []byte) (int, error) {
	_ = r.chunk.setReadDeadline(time.Now().Add(r.idle))
	if r.ctx.Err() != nil {
		return 0, context.Cause(r.ctx)
	}
	r.chunk.ear.listen()
	count, err := r.chunk.reader.Read(target)
	r.chunk.ear.stop()
	switch {
	case errors.Is(err, io.EOF):
		r.chunk.settled = true
	case err != nil:
		r.broken = true
	}
	return count, err
}
