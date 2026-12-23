package deadline

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

const pieceSize = 64 << 10

func Send(ctx context.Context, response huma.Context, source io.Reader, length int64, idle time.Duration) error {
	writer := response.BodyWriter()
	limit := func(time.Time) error { return nil }
	if connection, isConnection := writer.(http.ResponseWriter); isConnection {
		limit = http.NewResponseController(connection).SetWriteDeadline
	}
	release := WhenDone(ctx, func() { _ = limit(Past) })
	defer release()
	buffer := make([]byte, min(length, pieceSize))
	for remaining := length; remaining > 0; {
		count, ended := io.ReadFull(source, buffer[:min(remaining, pieceSize)])
		_ = limit(time.Now().Add(idle))
		if ctx.Err() != nil {
			return context.Cause(ctx)
		}
		if _, err := writer.Write(buffer[:count]); err != nil {
			return err
		}
		if ended != nil {
			return ended
		}
		remaining -= int64(count)
	}
	return nil
}
