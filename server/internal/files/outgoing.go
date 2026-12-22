package files

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

const pieceSize = 64 << 10

type outgoing struct {
	writer           io.Writer
	setWriteDeadline func(time.Time) error
}

func outgoingTo(ctx huma.Context) outgoing {
	target := outgoing{writer: ctx.BodyWriter(), setWriteDeadline: func(time.Time) error { return nil }}
	if response, isResponse := target.writer.(http.ResponseWriter); isResponse {
		target.setWriteDeadline = http.NewResponseController(response).SetWriteDeadline
	}
	return target
}

func (o outgoing) copyFrom(ctx context.Context, source io.Reader, length int64, idle time.Duration) error {
	release := whenDone(ctx, func() { _ = o.setWriteDeadline(past) })
	defer release()
	buffer := make([]byte, min(length, pieceSize))
	for remaining := length; remaining > 0; {
		count, ended := io.ReadFull(source, buffer[:min(remaining, pieceSize)])
		_ = o.setWriteDeadline(time.Now().Add(idle))
		if ctx.Err() != nil {
			return context.Cause(ctx)
		}
		if _, err := o.writer.Write(buffer[:count]); err != nil {
			return err
		}
		if ended != nil {
			return ended
		}
		remaining -= int64(count)
	}
	return nil
}
