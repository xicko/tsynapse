package files

import (
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/diskspace"
)

const smallDisk = 1000

func (h *harness) useSmallDisk() {
	h.service.measure = func(string) (diskspace.Space, error) {
		used := int64(0)
		for _, name := range h.storedFiles() {
			information, err := os.Stat(h.path(name))
			if err != nil {
				return diskspace.Space{}, err
			}
			used += information.Size()
		}
		return diskspace.Space{Free: reservedBytes + smallDisk - used, Total: reservedBytes + smallDisk}, nil
	}
}

func (h *harness) begin(name string, size, arrived int) Upload {
	h.t.Helper()
	upload := h.create(map[string]any{"name": name, "sizeBytes": size})
	h.wantAppended(h.append(upload.ID, 0, pattern(arrived, 1)), int64(arrived), "incomplete")
	return upload
}

func (h *harness) available() int64 {
	h.t.Helper()
	return coretest.Decode[FileSpace](h.t, h.get("/file-space").body).AvailableBytes
}

func TestAnUploadLivesWhileItMakesProgress(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(700, 1)
	fields := map[string]any{"name": "a", "sizeBytes": len(content), "sha256": hashOf(content)}
	upload := h.createWithKey(fields)
	for offset := 0; offset < 600; offset += 100 {
		h.wantAppended(h.append(upload.ID, int64(offset), content[offset:offset+100]), int64(offset+100), "incomplete")
		reached := coretest.Decode[Upload](t, h.get("/uploads/"+upload.ID).body)
		if want := h.clock.Now().Add(uploadLifetime); !reached.ExpiresAt.Equal(want) {
			t.Fatalf("after %d bytes the upload expires at %s, want %s", reached.ReceivedBytes, reached.ExpiresAt, want)
		}
		h.clock.advance(6 * 24 * time.Hour)
		h.sweep()
		if again := h.createWithKey(fields); again.ID != upload.ID {
			t.Fatalf("the repeated request started %s", again.ID)
		}
	}
	h.wantAppended(h.append(upload.ID, 600, content[600:]), 700, "complete")
	h.wantContent(upload.ID, content)
}

func TestWhatIsArrivingIsNeverTakenAway(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.useSmallDisk()
	content := pattern(800, 1)
	upload := h.begin("slow", 800, 200)
	h.clock.advance(uploadLifetime - time.Second)
	running := h.startAppend(upload.ID, 200)
	running.write(content[200:300])
	h.eventuallyWritten(upload.ID, 300)

	h.clock.advance(time.Minute)
	h.sweep()
	if received := h.received(upload.ID); received != 200 {
		t.Fatalf("receivedBytes = %d, want 200", received)
	}
	h.clock.advance(2 * uploadLifetime)
	h.sweep()
	if available := h.available(); available != 100 {
		t.Fatalf("%d bytes are available next to an upload that is arriving, want 100", available)
	}
	h.want(h.propose(map[string]any{"name": "new", "sizeBytes": 101}), http.StatusInsufficientStorage)
	running.write(content[300:])
	h.wantAppended(running.finish(), 800, "complete")
	h.wantContent(upload.ID, content)
}

func TestSpaceIsTakenBackFromTheUploadThatStoppedFirst(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.useSmallDisk()
	oldest := h.begin("oldest", 900, 300)
	h.clock.advance(reservationLifetime)
	older := h.begin("older", 600, 200)
	h.clock.advance(reservationLifetime)
	recent := h.begin("recent", 450, 100)
	h.clock.advance(reclaimableAfter - time.Second)

	if available := h.available(); available != 900 {
		t.Fatalf("%d bytes are available, want 900", available)
	}
	h.want(h.propose(map[string]any{"name": "too big", "sizeBytes": 901}), http.StatusInsufficientStorage)
	for _, id := range []string{oldest.ID, older.ID, recent.ID} {
		h.wantOnDisk(id, true)
	}

	h.create(map[string]any{"name": "fits as it is", "sizeBytes": 400})
	h.wantOnDisk(oldest.ID, true)
	h.create(map[string]any{"name": "needs some room", "sizeBytes": 300})
	h.want(h.get("/uploads/"+oldest.ID), http.StatusNotFound)
	h.wantOnDisk(oldest.ID, false)
	if received := h.received(older.ID); received != 200 {
		t.Fatalf("the newer upload is at %d, want 200", received)
	}

	h.clock.advance(time.Second)
	h.create(map[string]any{"name": "needs all", "sizeBytes": 300})
	h.wantOnDisk(older.ID, false)
	h.wantOnDisk(recent.ID, false)
	h.sweep()
}

func TestAnUploadThatGoesOnGetsTheSpaceOfOneThatStopped(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.useSmallDisk()
	stopped := h.begin("stopped", 900, 600)
	h.clock.advance(reclaimableAfter)
	content := pattern(500, 1)
	running := h.begin("running", 500, 300)
	h.wantAppended(h.append(running.ID, 300, content[300:]), 500, "complete")
	h.wantOnDisk(stopped.ID, false)
	h.wantContent(running.ID, content)
}

func TestAnUploadThatGoesOnKeepsItsSpace(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.useSmallDisk()
	content := pattern(600, 1)
	upload := h.begin("paused", 600, 300)
	h.clock.advance(reclaimableAfter)
	running := h.startAppend(upload.ID, 300)
	running.write(content[300:400])
	h.eventuallyWritten(upload.ID, 400)
	h.want(h.propose(map[string]any{"name": "new", "sizeBytes": 700}), http.StatusInsufficientStorage)
	running.write(content[400:])
	h.wantAppended(running.finish(), 600, "complete")
	h.wantContent(upload.ID, content)
}
