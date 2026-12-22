package files

import (
	"net/http"
	"os"
	"testing"

	"github.com/xicko/tsynapse/server/internal/events"
)

func TestUploadsAreRefusedWhileTheDiskIsAway(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	kept := h.store("kept", []byte("kept"))
	comeBack := h.takeDiskAway()

	h.want(h.propose(map[string]any{"name": "a", "sizeBytes": 4}), http.StatusServiceUnavailable)
	h.want(h.propose(map[string]any{"name": "empty", "sizeBytes": 0}), http.StatusServiceUnavailable)
	h.want(h.get("/files/"+kept.ID+"/content"), http.StatusServiceUnavailable)
	if left := h.storedFiles(); len(left) != 0 || h.rows() != 1 {
		t.Fatalf("%v and %d rows are left", left, h.rows())
	}

	comeBack()
	h.sweep()
	h.wantContent(kept.ID, []byte("kept"))
	added := h.store("added", []byte("added"))
	h.sweep()
	h.wantContent(added.ID, []byte("added"))
}

func TestAnUploadOutlivesAMissingDisk(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(1000, 1)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 1000, "sha256": hashOf(content)})
	h.wantAppended(h.append(upload.ID, 0, content[:900]), 900, "incomplete")
	comeBack := h.takeDiskAway()

	h.want(h.append(upload.ID, 900, content[900:]), http.StatusServiceUnavailable)
	if received := h.received(upload.ID); received != 900 {
		t.Fatalf("receivedBytes = %d, want 900", received)
	}

	comeBack()
	h.sweep()
	h.wantAppended(h.append(upload.ID, 900, content[900:]), 1000, "complete")
	h.wantContent(upload.ID, content)
}

func TestADirectoryUsedBeforeTheDiskIsNotTrusted(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.sweep()
	underneath := h.directory + ".underneath"
	h.rename(h.directory, underneath)
	h.sweep()
	file := h.store("a", []byte("a"))

	mounted := h.directory + ".mounted"
	h.rename(h.directory, mounted)
	h.rename(underneath, h.directory)
	h.wantForeign()
	if h.rows() != 1 || h.events.count(events.FileDeleted, file.ID) != 0 {
		t.Fatal("the row was deleted while its disk was away")
	}
	h.rename(h.directory, underneath)
	h.rename(mounted, h.directory)
	h.sweep()
	h.wantContent(file.ID, []byte("a"))
}

func TestDeletingEveryFileFreesALostDirectory(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	file := h.store("a", []byte("a"))
	h.takeDiskAway()
	h.want(h.propose(map[string]any{"name": "b", "sizeBytes": 1}), http.StatusServiceUnavailable)
	h.want(h.remove("/files/"+file.ID), http.StatusNoContent)
	h.wantContent(h.store("b", []byte("b")).ID, []byte("b"))
}

func (h *harness) takeDiskAway() func() {
	h.t.Helper()
	away := h.directory + ".away"
	h.rename(h.directory, away)
	return func() {
		h.t.Helper()
		if err := os.RemoveAll(h.directory); err != nil {
			h.t.Fatal(err)
		}
		h.rename(away, h.directory)
	}
}

func (h *harness) rename(from, to string) {
	h.t.Helper()
	if err := os.Rename(from, to); err != nil {
		h.t.Fatal(err)
	}
}
