package deadline

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

const pieceSize = 64 << 10

type patientWriter struct {
	ctx    context.Context
	target io.Writer
	limit  func(time.Time) error
	idle   time.Duration
}

func NewWriter(ctx context.Context, response huma.Context, idle time.Duration) (writer io.Writer, release func() bool) {
	made := &patientWriter{ctx: ctx, target: response.BodyWriter(), limit: func(time.Time) error { return nil }, idle: idle}
	if connection, isConnection := made.target.(http.ResponseWriter); isConnection {
		made.limit = http.NewResponseController(connection).SetWriteDeadline
	}
	return made, WhenDone(ctx, func() { _ = made.limit(Past) })
}

type patientResponse struct {
	http.ResponseWriter

	limit func(time.Time) error
	idle  time.Duration
}

func NewResponse(response http.ResponseWriter, idle time.Duration) http.ResponseWriter {
	return patientResponse{ResponseWriter: response, limit: http.NewResponseController(response).SetWriteDeadline, idle: idle}
}

func (r patientResponse) Write(piece []byte) (int, error) {
	_ = r.limit(time.Now().Add(r.idle))
	return r.ResponseWriter.Write(piece)
}

func (r patientResponse) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

func (w *patientWriter) Write(piece []byte) (int, error) {
	_ = w.limit(time.Now().Add(w.idle))
	if w.ctx.Err() != nil {
		return 0, context.Cause(w.ctx)
	}
	return w.target.Write(piece)
}

func Send(ctx context.Context, response huma.Context, source io.Reader, length int64, idle time.Duration) error {
	writer, release := NewWriter(ctx, response, idle)
	defer release()
	buffer := make([]byte, min(length, pieceSize))
	for remaining := length; remaining > 0; {
		count, ended := io.ReadFull(source, buffer[:min(remaining, pieceSize)])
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
