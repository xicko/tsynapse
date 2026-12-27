package files

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
)

func TestFilesExpire(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	kept := h.store("kept", []byte("kept"))
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 4, "expiresAt": h.clock.Now().Add(time.Hour)})
	h.wantAppended(h.append(upload.ID, 0, []byte("abcd")), 4, "complete")
	if file := h.file(upload.ID); file.ExpiresAt == nil || !file.ExpiresAt.Equal(h.clock.Now().Add(time.Hour)) {
		t.Fatalf("expiresAt = %v", file.ExpiresAt)
	}

	h.clock.advance(time.Hour - time.Second)
	h.sweep()
	h.wantContent(upload.ID, []byte("abcd"))

	h.clock.advance(time.Second)
	h.want(h.get("/files/"+upload.ID), http.StatusNotFound)
	h.want(h.get("/files/"+upload.ID+"/content"), http.StatusNotFound)
	if listed := coretest.Decode[page](t, h.get("/files").body); len(listed.Items) != 1 || listed.Items[0].ID != kept.ID {
		t.Fatalf("listed %+v, want only the kept file", listed.Items)
	}
	h.wantOnDisk(upload.ID, true)
	h.sweep()
	h.wantOnDisk(upload.ID, false)
	if h.rows() != 1 || h.events.count(events.FileDeleted, upload.ID) != 1 {
		t.Fatal("the expired file was not deleted and published once")
	}
	h.clock.advance(1000 * time.Hour)
	h.sweep()
	h.wantContent(kept.ID, []byte("kept"))
}

func TestUnfinishedUploadsExpire(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 1000})
	short := h.create(map[string]any{"name": "b", "sizeBytes": 1000, "expiresAt": h.clock.Now().Add(time.Hour)})
	if !short.ExpiresAt.Equal(h.clock.Now().Add(time.Hour)) {
		t.Fatalf("expiresAt = %v, want the file's own expiry", short.ExpiresAt)
	}
	h.wantAppended(h.append(upload.ID, 0, pattern(100, 1)), 100, "incomplete")

	h.clock.advance(time.Hour)
	h.want(h.get("/uploads/"+short.ID), http.StatusNotFound)
	h.sweep()
	h.wantOnDisk(short.ID, false)

	h.clock.advance(uploadLifetime - time.Hour - time.Second)
	h.sweep()
	h.wantOnDisk(upload.ID, true)

	h.clock.advance(time.Second)
	h.want(h.get("/uploads/"+upload.ID), http.StatusNotFound)
	h.want(h.append(upload.ID, 100, pattern(100, 1)), http.StatusNotFound)
	h.sweep()
	h.wantOnDisk(upload.ID, false)
	if h.rows() != 0 || h.events.count(events.FileDeleted, upload.ID) != 0 {
		t.Fatal("the stale upload was kept or published")
	}
}

func TestAnExpiryOfItsOwnEndsAnUploadThatIsArriving(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	upload := h.create(map[string]any{"name": "a", "sizeBytes": 1000, "expiresAt": h.clock.Now().Add(time.Hour)})
	running := h.startAppend(upload.ID, 0)
	running.write(pattern(100, 1))
	h.eventuallyWritten(upload.ID, 100)
	h.clock.advance(time.Hour)
	h.sweep()
	h.want(running.wait(), http.StatusNotFound)
	h.wantOnDisk(upload.ID, false)
}

func TestReconcileRemovesOrphansAndLostFiles(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	kept := h.store("kept", []byte("kept"))
	unfinished := h.create(map[string]any{"name": "unfinished", "sizeBytes": 10})
	lost := h.store("lost", []byte("lost"))
	lostUpload := h.create(map[string]any{"name": "lost upload", "sizeBytes": 10})
	for _, id := range []string{lost.ID, lostUpload.ID} {
		if err := os.Remove(h.path(id)); err != nil {
			t.Fatal(err)
		}
	}
	orphan := newID(t)
	for _, name := range []string{orphan, "notes.txt", "{" + newID(t) + "}"} {
		if err := os.WriteFile(h.path(name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	directory := newID(t)
	if err := os.Mkdir(h.path(directory), 0o700); err != nil {
		t.Fatal(err)
	}

	h.sweep()
	h.wantOnDisk(orphan, false)
	h.wantOnDisk("notes.txt", true)
	h.wantOnDisk(directory, true)
	h.wantOnDisk(unfinished.ID, true)
	h.wantContent(kept.ID, []byte("kept"))
	if len(h.storedFiles()) != 5 || h.rows() != 2 {
		t.Fatalf("%v and %d rows are left", h.storedFiles(), h.rows())
	}
	h.want(h.get("/files/"+lost.ID), http.StatusNotFound)
	h.want(h.get("/uploads/"+lostUpload.ID), http.StatusNotFound)
	if h.events.count(events.FileDeleted, lost.ID) != 1 || h.events.count(events.FileDeleted, lostUpload.ID) != 0 {
		t.Fatal("only the lost file should be published")
	}
}

func TestReconcileInBatches(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.sweep()
	const lost = sweepBatch + 3
	h.execute(`INSERT INTO files (device_id, name, size_bytes, received_bytes, sha256, completed_at)
		SELECT 'n1', 'lost', 0, 0, sha256(''), now() FROM generate_series(1, $1)`, lost)
	for range lost {
		if err := os.WriteFile(h.path(newID(t)), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	h.sweep()
	if left := h.storedFiles(); len(left) != 0 || h.rows() != 0 {
		t.Fatalf("%d files and %d rows are left", len(left), h.rows())
	}
}

func TestReconcileLeavesAnotherStoreAlone(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	file := h.store("a", []byte("a"))

	unmounted := h.directory + ".away"
	if err := os.Rename(h.directory, unmounted); err != nil {
		t.Fatal(err)
	}
	h.wantForeign()
	if h.rows() != 1 {
		t.Fatal("a missing disk deleted the rows")
	}
	if err := os.RemoveAll(h.directory); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(unmounted, h.directory); err != nil {
		t.Fatal(err)
	}
	h.sweep()
	h.wantContent(file.ID, []byte("a"))

	h.execute("DELETE FROM files")
	h.execute("UPDATE file_store SET id = $1", uuid.New())
	h.wantForeign()
	h.wantOnDisk(file.ID, true)
	if err := os.Remove(h.path(file.ID)); err != nil {
		t.Fatal(err)
	}
	h.sweep()
}

func TestSweepDuringUploadsLosesNothing(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	ctx, stop := context.WithCancel(t.Context())
	swept := make(chan error, 1)
	go func() {
		for ctx.Err() == nil {
			if err := errors.Join(h.service.expire(t.Context()), h.service.reconcile(t.Context())); err != nil {
				swept <- err
				return
			}
		}
		swept <- nil
	}()
	for number := range 40 {
		content := pattern(100, byte(number))
		h.wantContent(h.store("a", content).ID, content)
	}
	stop()
	if err := until.Received(t, swept); err != nil {
		t.Fatal(err)
	}
	if h.rows() != 40 || len(h.storedFiles()) != 40 {
		t.Fatalf("%d rows and %d files are left, want 40", h.rows(), len(h.storedFiles()))
	}
}

func TestRunCleansUpAtStart(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	expired := h.create(map[string]any{"name": "a", "sizeBytes": 0, "expiresAt": h.clock.Now().Add(time.Minute)})
	orphan := newID(t)
	if err := os.WriteFile(h.path(orphan), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	h.clock.advance(time.Hour)
	ctx, stop := context.WithCancel(t.Context())
	stopped := make(chan error, 1)
	go func() { stopped <- h.service.Run(ctx) }()
	until.True(h.t, "the expired file and the orphan are gone", func() bool { return len(h.storedFiles()) == 0 })
	stop()
	if err := until.Received(t, stopped); err != nil {
		t.Fatal(err)
	}
	if h.events.count(events.FileDeleted, expired.ID) != 1 {
		t.Fatal("the expiry was not published")
	}
}

func TestRunNamesTheSettingItCannotUse(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	blocked := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocked, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	h.fixture.Dependencies.Config.FilesDir = filepath.Join(blocked, "files")
	err := New(h.fixture.Dependencies).Run(t.Context())
	if err == nil || err.Error()[:len("TSYN_FILES_DIR")] != "TSYN_FILES_DIR" {
		t.Fatalf("Run() = %v, want an error that names TSYN_FILES_DIR", err)
	}
}

func (h *harness) sweep() {
	h.t.Helper()
	if err := errors.Join(h.service.expire(h.t.Context()), h.service.reconcile(h.t.Context())); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) wantForeign() {
	h.t.Helper()
	if err := h.service.reconcile(h.t.Context()); !errors.Is(err, errForeignDirectory) {
		h.t.Fatalf("reconcile() = %v, want %v", err, errForeignDirectory)
	}
}

func (h *harness) storedBytes(id string) int64 {
	h.t.Helper()
	var stored int64
	if err := h.fixture.Dependencies.Database.QueryRow(h.t.Context(), "SELECT received_bytes FROM files WHERE id = $1", id).Scan(&stored); err != nil {
		h.t.Fatal(err)
	}
	return stored
}

func (h *harness) rows() int {
	h.t.Helper()
	var count int
	if err := h.fixture.Dependencies.Database.QueryRow(h.t.Context(), "SELECT count(*) FROM files").Scan(&count); err != nil {
		h.t.Fatal(err)
	}
	return count
}
