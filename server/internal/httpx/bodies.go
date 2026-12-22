package httpx

import (
	"errors"
	"io"
	"net/http"
	"time"
)

const (
	bodyTimeout = 15 * time.Second
	restTimeout = 5 * time.Second
)

type trackedBody struct {
	io.ReadCloser
	finished bool
}

func (b *trackedBody) Read(target []byte) (int, error) {
	count, err := b.ReadCloser.Read(target)
	if errors.Is(err, io.EOF) {
		b.finished = true
	}
	return count, err
}

func limitBodies(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Body == nil || request.Body == http.NoBody {
			next.ServeHTTP(response, request)
			return
		}
		body := &trackedBody{ReadCloser: request.Body}
		request.Body = body
		connection := http.NewResponseController(response)

		_ = connection.SetReadDeadline(time.Now().Add(bodyTimeout))
		next.ServeHTTP(response, request)
		if !body.finished && response.Header().Get("Connection") != "close" {
			_ = connection.SetReadDeadline(time.Now().Add(restTimeout))
		}
	})
}
