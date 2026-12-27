package files

import (
	"net/http"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/until"
)

func TestASilentAppendGivesWayToANewerOne(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.service.leases.quiet = 200 * time.Millisecond
	content := pattern(1000, 1)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 1000, "sha256": hashOf(content)})
	silent := h.startAppend(upload.ID, 0)
	silent.write(content[:300])
	h.eventuallyWritten(upload.ID, 300)

	h.wantAppended(h.append(upload.ID, 300, content[300:]), 1000, "complete")
	h.wantOffset(silent.wait(), http.StatusConflict, 300)
	h.wantContent(upload.ID, content)
}

func TestReadingAnUploadCountsWhatASilentAppendBrought(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.service.leases.quiet = 200 * time.Millisecond
	content := pattern(1000, 1)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 1000, "sha256": hashOf(content)})
	silent := h.startAppend(upload.ID, 0)
	silent.write(content[:300])
	h.eventuallyWritten(upload.ID, 300)

	if received := h.received(upload.ID); received != 300 {
		t.Fatalf("the hub says that %d bytes arrived, want 300", received)
	}
	h.wantOffset(silent.wait(), http.StatusConflict, 300)
	h.wantAppended(h.append(upload.ID, 300, content[300:]), 1000, "complete")
}

func TestReadingAnUploadLeavesAMovingAppendAlone(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(1000, 1)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 1000, "sha256": hashOf(content)})
	moving := h.startAppend(upload.ID, 0)
	moving.write(content[:300])
	h.eventuallyWritten(upload.ID, 300)

	read := make(chan struct{})
	go func() {
		defer close(read)
		h.received(upload.ID)
	}()
	for offset := 300; offset < 1000; offset += 100 {
		moving.write(content[offset : offset+100])
	}
	h.wantAppended(moving.finish(), 1000, "complete")
	until.Received(t, read)
	h.wantContent(upload.ID, content)
}

func TestReadingAnUploadWaitsUntilTheSilentAppendIsSaved(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		leases, id, silent := newLeases(), uuid.New(), &ear{}
		silent.listen()
		turn, release, err := leases.acquire(t.Context(), id, silent, slowPatience)
		if err != nil {
			t.Fatal(err)
		}
		var isSaved atomic.Bool
		go func() {
			<-turn.Done()
			silent.stop()
			<-time.After(settleGrace / 2)
			isSaved.Store(true)
			release()
		}()
		leases.settle(t.Context(), id)
		if !isSaved.Load() {
			t.Fatal("the upload was read before the append that gave way was saved")
		}
	})
}
