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
)

const bufferSize = 256 << 10

var errChunkTooLong = errors.New("the chunk is longer than allowed")

type incoming struct {
	reader          io.Reader
	length          int64
	contentType     string
	setReadDeadline func(time.Time) error
}

func incomingFrom(ctx huma.Context) incoming {
	chunk := incoming{
		reader:          ctx.BodyReader(),
		length:          -1,
		contentType:     ctx.Header("Content-Type"),
		setReadDeadline: ctx.SetReadDeadline,
	}
	if chunk.reader == nil {
		chunk.reader = http.NoBody
	}
	if length, err := strconv.ParseInt(ctx.Header("Content-Length"), 10, 64); err == nil {
		chunk.length = length
	}
	return chunk
}

func (c incoming) checkType() error {
	if c.contentType == "" {
		return nil
	}
	if mediaType, _, err := mime.ParseMediaType(c.contentType); err != nil || mediaType != chunkType {
		return errWrongType
	}
	return nil
}

func (c incoming) atMost(allowed int64) int64 {
	if c.length >= 0 {
		return min(c.length, allowed)
	}
	return allowed
}

type transfer struct {
	written  int64
	received error
}

func (c incoming) copyTo(ctx context.Context, file *os.File, digest hash.Hash, allowed int64, idle time.Duration) (transfer, error) {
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

func (c incoming) guarded(ctx context.Context, idle time.Duration) (io.Reader, func()) {
	interrupted := make(chan struct{})
	release := context.AfterFunc(ctx, func() {
		defer close(interrupted)
		_ = c.setReadDeadline(time.Unix(1, 0))
	})
	stop := func() {
		if !release() {
			<-interrupted
		}
		_ = c.setReadDeadline(time.Time{})
	}
	return &impatientReader{ctx: ctx, chunk: c, idle: idle}, stop
}

type impatientReader struct {
	ctx   context.Context
	chunk incoming
	idle  time.Duration
}

func (r *impatientReader) Read(target []byte) (int, error) {
	_ = r.chunk.setReadDeadline(time.Now().Add(r.idle))
	if r.ctx.Err() != nil {
		return 0, context.Cause(r.ctx)
	}
	return r.chunk.reader.Read(target)
}
