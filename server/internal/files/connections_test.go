package files

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/httpx"
)

const slowPatience = 30 * time.Second

func (h *harness) dial() net.Conn {
	h.t.Helper()
	address, _, _ := strings.Cut(strings.TrimPrefix(h.url, "http://"), "/")
	connection, err := new(net.Dialer).DialContext(h.t.Context(), "tcp", address)
	if err != nil {
		h.t.Fatal(err)
	}
	h.t.Cleanup(func() { connection.Close() })
	if err := connection.SetDeadline(time.Now().Add(slowPatience)); err != nil {
		h.t.Fatal(err)
	}
	return connection
}

func (h *harness) speak(connection net.Conn, method, path string, headers map[string]string) {
	h.t.Helper()
	head := fmt.Sprintf("%s %s%s HTTP/1.1\r\nHost: 127.0.0.1\r\n", method, httpx.BasePath, path)
	for name, value := range headers {
		head += name + ": " + value + "\r\n"
	}
	if _, err := io.WriteString(connection, head+"\r\n"); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) hear(connection net.Conn) *http.Response {
	h.t.Helper()
	response, err := http.ReadResponse(bufio.NewReader(connection), nil)
	if err != nil {
		h.t.Fatalf("read the answer: %v", err)
	}
	h.t.Cleanup(func() { response.Body.Close() })
	return response
}

func promise(offset int64, length int) map[string]string {
	headers := appendHeaders(offset)
	headers["Content-Length"] = fmt.Sprint(length)
	return headers
}

func TestARefusedChunkIsAnsweredWithoutItsBody(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 1000})
	noOffset := promise(0, 500)
	delete(noOffset, "Upload-Offset")
	wrongType := promise(0, 500)
	wrongType["Content-Type"] = "text/plain"
	cases := map[string]struct {
		id      string
		headers map[string]string
		want    int
	}{
		"a wrong offset":     {id: upload.ID, headers: promise(7, 500), want: http.StatusConflict},
		"no such upload":     {id: newID(t), headers: promise(0, 500), want: http.StatusNotFound},
		"a chunk too long":   {id: upload.ID, headers: promise(0, 2000), want: http.StatusRequestEntityTooLarge},
		"a wrong type":       {id: upload.ID, headers: wrongType, want: http.StatusUnsupportedMediaType},
		"no offset":          {id: upload.ID, headers: noOffset, want: http.StatusUnprocessableEntity},
		"an id that is none": {id: "none", headers: promise(0, 500), want: http.StatusUnprocessableEntity},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			connection := h.dial()
			h.speak(connection, http.MethodPatch, "/uploads/"+testCase.id, testCase.headers)
			if got := h.hear(connection); got.StatusCode != testCase.want {
				t.Fatalf("status = %d, want %d", got.StatusCode, testCase.want)
			}
		})
	}
	t.Run("too many bytes of unknown length", func(t *testing.T) {
		t.Parallel()
		endless := h.create(map[string]any{"name": "b", "sizeBytes": 4})
		connection := h.dial()
		headers := appendHeaders(0)
		headers["Transfer-Encoding"] = "chunked"
		h.speak(connection, http.MethodPatch, "/uploads/"+endless.ID, headers)
		if _, err := io.WriteString(connection, "5\r\nabcde\r\n"); err != nil {
			t.Fatal(err)
		}
		if got := h.hear(connection); got.StatusCode != http.StatusRequestEntityTooLarge {
			t.Fatalf("status = %d, want 413", got.StatusCode)
		}
	})
}

func TestARefusalKeepsTheConnection(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 10})
	connection := h.dial()
	reader := bufio.NewReader(connection)
	for range 3 {
		h.speak(connection, http.MethodPatch, "/uploads/"+upload.ID, promise(3, 4))
		if _, err := io.WriteString(connection, "abcd"); err != nil {
			t.Fatal(err)
		}
		response, err := http.ReadResponse(reader, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.Copy(io.Discard, response.Body); err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusConflict || response.Close {
			t.Fatalf("status = %d, close = %v", response.StatusCode, response.Close)
		}
	}
}

func TestAQueuedAppendIsNotKeptForever(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.service.patience = time.Second
	content := pattern(1000, 1)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 1000, "sha256": hashOf(content)})
	first := h.startAppend(upload.ID, 0)
	first.write(content[:400])
	h.eventuallyWritten(upload.ID, 400)

	gone := h.dial()
	h.speak(gone, http.MethodPatch, "/uploads/"+upload.ID, promise(0, 1000))
	until.True(h.t, "the abandoned append waits", func() bool { return h.claims(upload.ID) == 2 })
	gone.Close()
	until.True(h.t, "the abandoned append is let go", func() bool { return h.claims(upload.ID) == 1 })

	h.wantOffset(h.append(upload.ID, 0, content), http.StatusConflict, 0)
	h.wantAppended(first.finish(), 400, "incomplete")
	h.wantAppended(h.append(upload.ID, 400, content[400:]), 1000, "complete")
	h.wantContent(upload.ID, content)
}

func TestAnEmptyChunkMayWaitItsTurn(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 1000})
	first := h.startAppend(upload.ID, 0)
	first.write(pattern(10, 1))
	h.eventuallyWritten(upload.ID, 10)
	connection := h.dial()
	h.speak(connection, http.MethodPatch, "/uploads/"+upload.ID, promise(10, 0))
	until.True(h.t, "the empty chunk waits", func() bool { return h.claims(upload.ID) == 2 })
	<-time.After(restTimeout + time.Second)
	h.wantAppended(first.finish(), 10, "incomplete")
	if got := h.hear(connection); got.StatusCode != http.StatusNoContent || got.Header.Get("Upload-Offset") != "10" {
		t.Fatalf("status = %d, Upload-Offset = %q", got.StatusCode, got.Header.Get("Upload-Offset"))
	}
}

func TestTheQueueOfAnUploadIsShort(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 1000})
	first := h.startAppend(upload.ID, 0)
	first.write(pattern(10, 1))
	h.eventuallyWritten(upload.ID, 10)

	oldest := h.startAppend(upload.ID, 0)
	until.True(h.t, "one append waits", func() bool { return h.claims(upload.ID) == 2 })
	var waiting []*slowAppend
	for number := range maxWaiting {
		waiting = append(waiting, h.startAppend(upload.ID, 0))
		until.True(h.t, "the queue fills", func() bool { return h.claims(upload.ID) == min(3+number, maxWaiting+1) })
	}
	h.wantOffset(oldest.finish(), http.StatusConflict, 0)
	h.wantAppended(first.finish(), 10, "incomplete")
	for _, late := range waiting {
		h.wantOffset(late.finish(), http.StatusConflict, 10)
	}
}

func TestTheNewestAppendGoesFirst(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(100, 1)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 100, "sha256": hashOf(content)})
	first := h.startAppend(upload.ID, 0)
	first.write(content[:10])
	h.eventuallyWritten(upload.ID, 10)
	for number := range 3 {
		h.speak(h.dial(), http.MethodPatch, "/uploads/"+upload.ID, promise(10, 90))
		until.True(h.t, "a silent append waits", func() bool { return h.claims(upload.ID) == 2+number })
	}
	live := make(chan answer, 1)
	go func() {
		got, err := h.send(t.Context(), http.MethodPatch, "/uploads/"+upload.ID, appendHeaders(10), bytes.NewReader(content[10:]))
		if err != nil {
			t.Error(err)
		}
		live <- got
	}()
	until.True(h.t, "the live append waits", func() bool { return h.claims(upload.ID) == 5 })
	h.wantAppended(first.finish(), 10, "incomplete")
	select {
	case got := <-live:
		h.wantAppended(got, 100, "complete")
	case <-time.After(patience):
		t.Fatal("the live append waited for the silent ones")
	}
}

func TestStoppingEndsQueuedAndLateAppends(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(1000, 1)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 1000, "sha256": hashOf(content)})
	stop := h.run()
	first := h.startAppend(upload.ID, 0)
	first.write(content[:300])
	h.eventuallyWritten(upload.ID, 300)
	second := h.startAppend(upload.ID, 300)
	until.True(h.t, "a second append waits", func() bool { return h.claims(upload.ID) == 2 })

	stop()
	h.wantOffset(first.wait(), http.StatusServiceUnavailable, 300)
	h.want(second.wait(), http.StatusServiceUnavailable)
	h.want(h.startAppend(upload.ID, 300).wait(), http.StatusServiceUnavailable)
	h.restart()
	h.wantAppended(h.append(upload.ID, 300, content[300:]), 1000, "complete")
	h.wantContent(upload.ID, content)
}

func (h *harness) run() func() {
	h.t.Helper()
	ctx, cancel := context.WithCancel(h.t.Context())
	stopped := make(chan error, 1)
	go func() { stopped <- h.service.Run(ctx) }()
	return func() {
		h.t.Helper()
		cancel()
		if err := until.Received(h.t, stopped); err != nil {
			h.t.Fatal(err)
		}
	}
}
