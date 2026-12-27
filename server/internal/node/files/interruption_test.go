package files

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"sync"
	"testing"
	"testing/iotest"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
)

func TestANewerChunkTakesOver(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.patience.silent = time.Hour
	content := pattern(1000, 1)
	sent := h.introduce(described("a.txt", content))
	stuck := sent.startAppend(0, 1000)
	if _, err := stuck.Write(content[:300]); err != nil {
		t.Fatal(err)
	}
	until.True(t, "the first bytes", func() bool { return h.written(sent) == 300 })

	got := sent.append(0, content[:10])
	sent.want(got, http.StatusConflict)
	if got.header.Get("Upload-Offset") != "300" {
		t.Fatalf("the newer chunk is sent to %s, want 300", got.header.Get("Upload-Offset"))
	}
	stuck.wait(t)
	sent.wantAppended(sent.append(300, content[300:]), 1000, "complete")
	h.wantContent("a.txt", content)
	h.wantSettled()
}

func (h *harness) written(sent introduction) int64 {
	h.folder.mutex.Lock()
	defer h.folder.mutex.Unlock()
	if h.folder.promised == 0 {
		return 0
	}
	return h.sizeOf(sent) - h.folder.promised
}

func (h *harness) sizeOf(sent introduction) int64 {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return h.arrivals[sent.UploadID].expected.SizeBytes
}

func TestAChunkThatEndsEarlyIsContinued(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(1000, 1)
	sent := h.introduce(described("a.txt", content))
	ctx, cut := context.WithCancel(t.Context())
	lost := sent.request(ctx, http.MethodPatch, chunkHeaders(0), &cutBody{content: content[:300], cut: cut})
	lost.ContentLength = 1000
	if _, err := exchange(lost); err == nil {
		t.Fatal("the connection was not cut")
	}
	until.True(t, "the bytes that arrived", func() bool { return sent.received() == 300 })
	sent.wantAppended(sent.append(300, content[300:]), 1000, "complete")
	h.wantContent("a.txt", content)
}

type cutBody struct {
	content []byte
	cut     func()
}

func (b *cutBody) Read(target []byte) (int, error) {
	if len(b.content) == 0 {
		<-time.After(50 * time.Millisecond)
		b.cut()
		return 0, context.Canceled
	}
	count := copy(target, b.content)
	b.content = b.content[count:]
	return count, nil
}

func TestASilentSenderLosesItsTurn(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.patience.silent = 500 * time.Millisecond
	content := pattern(100, 1)
	sent := h.introduce(described("a.txt", content))
	stuck := sent.startAppend(0, 100)
	if _, err := stuck.Write(content[:30]); err != nil {
		t.Fatal(err)
	}
	if err := until.Received(t, stuck.answered); err == nil && stuck.got.status != http.StatusBadRequest {
		t.Fatalf("a silent sender got %d", stuck.got.status)
	}
	if got := sent.received(); got != 30 {
		t.Fatalf("received = %d, want 30", got)
	}
}

func TestCancellingRemovesTheUnfinishedFile(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(1000, 1)
	sent := h.introduce(described("a.txt", content))
	stuck := sent.startAppend(0, 1000)
	if _, err := stuck.Write(content[:300]); err != nil {
		t.Fatal(err)
	}
	until.True(t, "the first bytes", func() bool { return h.written(sent) == 300 })
	sent.want(sent.ask(http.MethodDelete), http.StatusNoContent)
	stuck.wait(t)
	h.wantSettled()
	h.wantNames()
	until.True(t, "the listener to close", func() bool { return !h.isOpen() })
}

func TestStoppingPutsTheUnfinishedFileAside(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(1000, 1)
	sent := h.introduce(described("a.txt", content))
	stuck := sent.startAppend(0, 1000)
	if _, err := stuck.Write(content[:300]); err != nil {
		t.Fatal(err)
	}
	until.True(t, "the first bytes", func() bool { return h.written(sent) == 300 })
	h.close()
	stuck.wait(t)
	h.wantAside(1)
	if _, err := h.expect(t.Context(), described("b.txt", content)); err == nil {
		t.Fatal("a stopped computer still expects files")
	}
}

func TestAChunkThatWasInterruptedGetsNoTurn(t *testing.T) {
	t.Parallel()
	waiting, err := newArrival("key", described("a.txt", pattern(10, 1)))
	if err != nil {
		t.Fatal(err)
	}
	interrupted, interrupt := context.WithCancel(t.Context())
	interrupt()
	for range 100 {
		if _, _, err := waiting.take(interrupted); err == nil {
			t.Fatal("a chunk got its turn after it was interrupted")
		}
	}
	_, finish, err := waiting.take(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	finish()
}

func TestAFileHasArrivedOnlyOnceItIsKept(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(100, 1)
	sent := h.introduce(described("a.txt", content))
	sent.wantAppended(sent.append(0, content[:40]), 40, "incomplete")
	h.mutex.Lock()
	expected := h.arrivals[sent.UploadID]
	h.mutex.Unlock()
	h.allowNewFiles(false)
	sent.want(sent.append(40, content[40:]), http.StatusInternalServerError)
	h.allowNewFiles(true)
	if got := expected.received.Load(); got != 40 {
		t.Fatalf("a file that was not kept counts as received up to %d", got)
	}
	if !sent.isGone() {
		t.Fatal("the computer still answers for a file that it did not keep")
	}
}

func (h *harness) allowNewFiles(allowed bool) {
	h.t.Helper()
	mode := os.FileMode(0o500)
	if allowed {
		mode = 0o700
	}
	if err := os.Chmod(h.directory, mode); err != nil {
		h.t.Fatal(err)
	}
}

func TestABrokenConnectionAfterTheLastByteChangesNothing(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(100, 1)
	expected, err := newArrival("key", described("a.txt", content))
	if err != nil {
		t.Fatal(err)
	}
	broken := iotest.ErrReader(errors.New("the connection broke"))
	if err := expected.receive(t.Context(), h.ledger, io.MultiReader(bytes.NewReader(content), broken)); err != nil {
		t.Fatal(err)
	}
	if !expected.finished.Load() || expected.received.Load() != 100 {
		t.Fatalf("the file is kept up to %d", expected.received.Load())
	}
	h.wantContent("a.txt", content)
}

func TestFilesWithTheSameNameArriveTogether(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(5000, 1)
	var group sync.WaitGroup
	for number := range 8 {
		wanted := described("same.bin", content)
		wanted.Key = "key-" + strconv.Itoa(number)
		sent := h.introduce(wanted)
		group.Go(func() {
			for offset := 0; offset < len(content); offset += 1000 {
				chunk := bytes.NewReader(content[offset : offset+1000])
				got, err := exchange(sent.request(t.Context(), http.MethodPatch, chunkHeaders(int64(offset)), chunk))
				if err != nil || got.status != http.StatusNoContent {
					t.Errorf("a chunk got %d %s, %v", got.status, got.body, err)
					return
				}
			}
		})
	}
	group.Wait()
	want := []string{"same.bin"}
	for number := 2; number <= 8; number++ {
		want = append(want, "same ("+strconv.Itoa(number)+").bin")
	}
	h.wantNames(want...)
	for _, name := range want {
		h.wantContent(name, content)
	}
	h.wantSettled()
}
