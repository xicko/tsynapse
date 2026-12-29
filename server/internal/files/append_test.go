package files

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/httpx"
)

func TestUploadSurvivesARestart(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(100_003, 1)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": len(content), "sha256": hashOf(content)})
	h.wantAppended(h.append(upload.ID, 0, content[:50_001]), 50_001, "incomplete")

	unconfirmed, err := os.OpenFile(h.path(upload.ID), os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := unconfirmed.Write(pattern(70_000, 9)); err != nil {
		t.Fatal(err)
	}
	unconfirmed.Close()
	h.restart()

	if received := h.received(upload.ID); received != 50_001 {
		t.Fatalf("receivedBytes = %d after a restart, want 50001", received)
	}
	h.wantAppended(h.append(upload.ID, 50_001, content[50_001:]), int64(len(content)), "complete")
	h.eventuallyWritten(upload.ID, int64(len(content)))
	h.wantContent(upload.ID, content)
}

func TestWrongOffsets(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(100, 1)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 100, "sha256": hashOf(content)})
	h.wantAppended(h.append(upload.ID, 0, content[:40]), 40, "incomplete")
	for _, offset := range []int64{0, 39, 41, 100, 1 << 40} {
		h.wantOffset(h.append(upload.ID, offset, content[:10]), http.StatusConflict, 40)
	}
	h.want(h.append(upload.ID, -1, content[:10]), http.StatusUnprocessableEntity)
	h.want(h.call(http.MethodPatch, "/uploads/"+upload.ID, map[string]string{"Content-Type": chunkType}, bytes.NewReader(content)), http.StatusUnprocessableEntity)
	h.want(h.append(newID(t), 0, content), http.StatusNotFound)
	h.want(h.append("..%2F..%2Fetc", 0, content), http.StatusUnprocessableEntity)
	h.wantAppended(h.append(upload.ID, 40, content[40:]), 100, "complete")
	h.wantContent(upload.ID, content)
}

func TestWrongOffsetAnswersALargeChunk(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 40 << 20})
	h.wantOffset(h.append(upload.ID, 1, pattern(16<<20, 1)), http.StatusConflict, 0)
}

func TestChunkMayNotBeTooLong(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(100, 1)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 100, "sha256": hashOf(content)})
	h.wantAppended(h.append(upload.ID, 0, content[:40]), 40, "incomplete")
	h.wantOffset(h.append(upload.ID, 40, pattern(61, 2)), http.StatusRequestEntityTooLarge, 40)
	undeclared := io.MultiReader(bytes.NewReader(pattern(61, 2)))
	h.wantOffset(h.call(http.MethodPatch, "/uploads/"+upload.ID, appendHeaders(40), undeclared), http.StatusRequestEntityTooLarge, 40)
	h.wantAppended(h.append(upload.ID, 40, content[40:]), 100, "complete")
	h.wantContent(upload.ID, content)

	large := h.create(map[string]any{"name": "a", "sizeBytes": 1 << 30})
	h.wantOffset(h.call(http.MethodPatch, "/uploads/"+large.ID, appendHeaders(0), io.LimitReader(zeros{}, maxChunk+1)), http.StatusRequestEntityTooLarge, 0)
	h.wantAppended(h.call(http.MethodPatch, "/uploads/"+large.ID, appendHeaders(0), io.LimitReader(zeros{}, maxChunk)), maxChunk, "incomplete")
}

type zeros struct{}

func (zeros) Read(target []byte) (int, error) {
	clear(target)
	return len(target), nil
}

func TestChunkMustBeRawBytes(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 10})
	headers := appendHeaders(0)
	for _, mediaType := range []string{"application/json", "multipart/form-data; boundary=x", ";"} {
		headers["Content-Type"] = mediaType
		h.want(h.call(http.MethodPatch, "/uploads/"+upload.ID, headers, bytes.NewReader(pattern(10, 1))), http.StatusUnsupportedMediaType)
	}
	if received := h.received(upload.ID); received != 0 {
		t.Fatalf("receivedBytes = %d, want 0", received)
	}
	delete(headers, "Content-Type")
	h.wantAppended(h.call(http.MethodPatch, "/uploads/"+upload.ID, headers, bytes.NewReader(pattern(10, 1))), 10, "complete")
}

type drip struct {
	remaining []byte
}

func (d *drip) Read(target []byte) (int, error) {
	if len(d.remaining) == 0 {
		return 0, io.EOF
	}
	<-time.After(time.Millisecond)
	count := copy(target[:min(len(target), 100)], d.remaining)
	d.remaining = d.remaining[count:]
	return count, nil
}

func TestRacingAppendsDoNotInterleave(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	const racers, size = 8, 3000
	upload := h.create(map[string]any{"name": "a", "sizeBytes": size + 1})
	answers := make([]answer, racers)
	var running sync.WaitGroup
	for racer := range racers {
		running.Go(func() {
			body := &drip{remaining: bytes.Repeat([]byte{byte('a' + racer)}, size)}
			got, err := h.send(t.Context(), http.MethodPatch, "/uploads/"+upload.ID, appendHeaders(0), body)
			if err != nil {
				t.Error(err)
			}
			answers[racer] = got
		})
	}
	running.Wait()

	winner := -1
	for racer, got := range answers {
		if got.status == http.StatusNoContent {
			if winner >= 0 {
				t.Fatal("two racing appends succeeded")
			}
			winner = racer
			h.wantAppended(got, size, "incomplete")
			continue
		}
		h.wantOffset(got, http.StatusConflict, size)
	}
	if winner < 0 {
		t.Fatal("no append succeeded")
	}
	h.wantAppended(h.append(upload.ID, size, []byte("!")), size+1, "complete")
	want := append(bytes.Repeat([]byte{byte('a' + winner)}, size), '!')
	h.wantContent(upload.ID, want)
	if file := h.file(upload.ID); file.SHA256 != hashOf(want) {
		t.Fatalf("sha256 = %s, want %s", file.SHA256, hashOf(want))
	}
}

func TestSecondAppendWaitsForTheFirst(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(1000, 1)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 1000, "sha256": hashOf(content)})
	first := h.startAppend(upload.ID, 0)
	first.write(content[:300])
	h.eventuallyWritten(upload.ID, 300)

	second := h.startAppend(upload.ID, 0)
	until.True(h.t, "a second append waits", func() bool { return h.claims(upload.ID) == 2 })
	abandoned := h.startAppend(upload.ID, 0)
	until.True(h.t, "a third append waits", func() bool { return h.claims(upload.ID) == 3 })
	abandoned.cancel()

	first.write(content[300:600])
	h.wantAppended(first.finish(), 600, "incomplete")
	h.wantOffset(second.finish(), http.StatusConflict, 600)
	h.wantAppended(h.append(upload.ID, 600, content[600:]), 1000, "complete")
	h.wantContent(upload.ID, content)
	until.True(h.t, "every lease is released", func() bool {
		h.service.leases.mutex.Lock()
		defer h.service.leases.mutex.Unlock()
		return len(h.service.leases.held) == 0
	})
}

func (h *harness) claims(id string) int {
	h.service.leases.mutex.Lock()
	defer h.service.leases.mutex.Unlock()
	if held, found := h.service.leases.held[uuid.MustParse(id)]; found {
		return 1 + len(held.waiting)
	}
	return 0
}

func TestDisconnectKeepsWhatArrived(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(1000, 1)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 1000, "sha256": hashOf(content)})
	running := h.startAppend(upload.ID, 0)
	running.write(content[:333])
	h.eventuallyWritten(upload.ID, 333)
	running.cancel()

	until.True(h.t, "the partial chunk is saved", func() bool { return h.received(upload.ID) == 333 })
	h.restart()
	h.wantAppended(h.append(upload.ID, 333, content[333:]), 1000, "complete")
	h.wantContent(upload.ID, content)
}

func TestStalledChunkIsReleased(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.service.idle = 200 * time.Millisecond
	content := pattern(1000, 1)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 1000, "sha256": hashOf(content)})
	running := h.startAppend(upload.ID, 0)
	running.write(content[:250])
	h.wantOffset(running.wait(), http.StatusRequestTimeout, 250)
	h.wantAppended(h.append(upload.ID, 250, content[250:]), 1000, "complete")
	h.wantContent(upload.ID, content)
}

func TestStalledChunkOfKnownLengthIsReleased(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.service.idle = 200 * time.Millisecond
	content := pattern(1000, 1)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 1000, "sha256": hashOf(content)})
	address, _, _ := strings.Cut(strings.TrimPrefix(h.url, "http://"), "/")
	connection, err := new(net.Dialer).DialContext(t.Context(), "tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	if err := connection.SetDeadline(time.Now().Add(patience)); err != nil {
		t.Fatal(err)
	}
	head := fmt.Sprintf("PATCH %s/uploads/%s HTTP/1.1\r\nHost: 127.0.0.1\r\nUpload-Offset: 0\r\nContent-Length: 1000\r\n\r\n", httpx.BasePath, upload.ID)
	if _, err := connection.Write(append([]byte(head), content[:250]...)); err != nil {
		t.Fatal(err)
	}
	response, err := http.ReadResponse(bufio.NewReader(connection), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusRequestTimeout || response.Header.Get("Upload-Offset") != "250" || !response.Close {
		t.Fatalf("unexpected response %d %v", response.StatusCode, response.Header)
	}
	h.wantAppended(h.append(upload.ID, 250, content[250:]), 1000, "complete")
	h.wantContent(upload.ID, content)
}

func TestSlowChunkIsNotStalled(t *testing.T) {
	const idle = 30 * time.Second
	for name, check := range map[string]struct {
		pause time.Duration
		want  int64
	}{"each byte in time": {idle - time.Second, 10}, "each byte too late": {idle + time.Second, 1}} {
		t.Run(name, func(t *testing.T) {
			file, err := os.Create(filepath.Join(t.TempDir(), "chunk"))
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			synctest.Test(t, func(t *testing.T) {
				sender, receiver := net.Pipe()
				ended := make(chan struct{})
				defer func() { _ = receiver.Close(); <-ended }()
				go func() {
					defer close(ended)
					defer sender.Close()
					for _, value := range pattern(10, 1) {
						if _, err := sender.Write([]byte{value}); err != nil {
							return
						}
						<-time.After(check.pause)
					}
				}()
				chunk := &incoming{reader: receiver, ear: &ear{}, setReadDeadline: receiver.SetReadDeadline, closeConnection: func() { _ = receiver.Close() }}
				copied, err := chunk.copyTo(t.Context(), file, sha256.New(), 10, idle)
				if err != nil || copied.written != check.want || (copied.received == nil) != (check.want == 10) {
					t.Fatalf("copied %+v, %v, want %d bytes", copied, err, check.want)
				}
			})
		})
	}
}

func TestCancelStopsARunningAppend(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 1000})
	running := h.startAppend(upload.ID, 0)
	running.write(pattern(100, 1))
	h.eventuallyWritten(upload.ID, 100)

	h.want(h.remove("/uploads/"+upload.ID), http.StatusNoContent)
	h.want(running.wait(), http.StatusNotFound)
	h.want(h.get("/uploads/"+upload.ID), http.StatusNotFound)
	h.want(h.remove("/uploads/"+upload.ID), http.StatusNotFound)
	h.want(h.append(upload.ID, 0, pattern(1000, 1)), http.StatusNotFound)
	h.wantOnDisk(upload.ID, false)
	if h.events.count(events.FileCreated, upload.ID)+h.events.count(events.FileDeleted, upload.ID) != 0 {
		t.Fatal("a cancelled upload was published")
	}
}

func TestCancelRacesTheLastChunk(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	for range 30 {
		upload := h.create(map[string]any{"name": "a", "sizeBytes": 100})
		cancelled := make(chan answer, 1)
		go func() {
			got, err := h.send(t.Context(), http.MethodDelete, "/uploads/"+upload.ID, nil, nil)
			if err != nil {
				t.Error(err)
			}
			cancelled <- got
		}()
		appended, removed := h.append(upload.ID, 0, pattern(100, 1)), until.Received(t, cancelled)
		switch appended.status {
		case http.StatusNoContent:
			h.want(removed, http.StatusConflict)
			h.wantContent(upload.ID, pattern(100, 1))
		default:
			h.want(appended, http.StatusNotFound)
			h.want(removed, http.StatusNoContent)
			h.want(h.get("/files/"+upload.ID), http.StatusNotFound)
			h.wantOnDisk(upload.ID, false)
		}
	}
}

func TestShutdownSavesARunningAppend(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(1000, 1)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 1000, "sha256": hashOf(content)})
	ctx, stop := context.WithCancel(t.Context())
	stopped := make(chan error, 1)
	go func() { stopped <- h.service.Run(ctx) }()
	running := h.startAppend(upload.ID, 0)
	running.write(content[:700])
	h.eventuallyWritten(upload.ID, 700)

	stop()
	if err := until.Received(t, stopped); err != nil {
		t.Fatal(err)
	}
	h.wantOffset(running.wait(), http.StatusServiceUnavailable, 700)
	h.restart()
	h.wantAppended(h.append(upload.ID, 700, content[700:]), 1000, "complete")
	h.wantContent(upload.ID, content)
}

func TestLostContentEndsTheUpload(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	damage := map[string]func(path string) error{
		"removed": os.Remove,
		"shorter": func(path string) error { return os.Truncate(path, 10) },
	}
	for name, harm := range damage {
		upload := h.create(map[string]any{"name": name, "sizeBytes": 100})
		h.wantAppended(h.append(upload.ID, 0, pattern(50, 1)), 50, "incomplete")
		if err := harm(h.path(upload.ID)); err != nil {
			t.Fatal(err)
		}
		h.want(h.append(upload.ID, 50, pattern(50, 1)), http.StatusNotFound)
		h.want(h.get("/uploads/"+upload.ID), http.StatusNotFound)
		h.wantOnDisk(upload.ID, false)
	}
}

func TestManyUploadsAtOnce(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	var running sync.WaitGroup
	for number := range 12 {
		running.Go(func() {
			content := pattern(5000, byte(number))
			body := fmt.Sprintf(`{"name":"%d","sizeBytes":5000,"sha256":"%s"}`, number, hashOf(content))
			created, err := h.send(t.Context(), http.MethodPost, "/uploads", map[string]string{"Content-Type": "application/json"}, bytes.NewReader([]byte(body)))
			if err != nil || created.status != http.StatusCreated {
				t.Errorf("create: %d, %v", created.status, err)
				return
			}
			id := coretest.Decode[Upload](t, created.body).ID
			for offset := 0; offset < len(content); offset += 1000 {
				got, err := h.send(t.Context(), http.MethodPatch, "/uploads/"+id, appendHeaders(int64(offset)), bytes.NewReader(content[offset:offset+1000]))
				if err != nil || got.status != http.StatusNoContent {
					t.Errorf("append at %d: %d %s, %v", offset, got.status, got.body, err)
					return
				}
			}
		})
	}
	running.Wait()
	if listed := coretest.Decode[page](t, h.get("/files").body); len(listed.Items) != 12 {
		t.Fatalf("listed %d files, want 12", len(listed.Items))
	}
}
