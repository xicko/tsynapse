package files

import (
	"bytes"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/backup"
)

func (h *harness) previews() []string {
	h.t.Helper()
	found, err := filepath.Glob(filepath.Join(h.directory, "*"+previewSuffix))
	if err != nil {
		h.t.Fatal(err)
	}
	return found
}

func (h *harness) onlyPreview() string {
	h.t.Helper()
	found := h.previews()
	if len(found) != 1 {
		h.t.Fatalf("%d previews are on the disk, want one", len(found))
	}
	return found[0]
}

func (h *harness) count(query string) int {
	h.t.Helper()
	var count int
	if err := h.fixture.Dependencies.Database.QueryRow(h.t.Context(), query).Scan(&count); err != nil {
		h.t.Fatal(err)
	}
	return count
}

func (h *harness) film(name string, frame []byte) File {
	h.t.Helper()
	const film = "\x00\x00\x00\x18ftypisom"
	upload := h.create(map[string]any{"name": name, "sizeBytes": len(film)})
	if frame != nil {
		h.want(h.addPreview(upload.ID, frame), http.StatusNoContent)
	}
	h.wantAppended(h.append(upload.ID, 0, []byte(film)), int64(len(film)), "complete")
	return h.file(upload.ID)
}

func (h *harness) addPreview(id string, frame []byte) answer {
	h.t.Helper()
	return h.call(http.MethodPut, "/files/"+id+"/thumbnail", map[string]string{"Content-Type": "image/jpeg"}, bytes.NewReader(frame))
}

func (h *harness) wantPreview(id string, want []byte) {
	h.t.Helper()
	got := h.get("/files/" + id + "/thumbnail")
	h.want(got, http.StatusOK)
	if !bytes.Equal(got.body, want) {
		h.t.Fatalf("the preview of %s is another one", id)
	}
}

func (h *harness) keepInDatabase(id string, frame []byte) {
	h.t.Helper()
	h.execute("INSERT INTO file_thumbnails (file_id, content, created_at) VALUES ($1, $2, now())", id, frame)
	h.execute("UPDATE files SET has_thumbnail = true WHERE id = $1", id)
}

func TestPreviewsMoveOutOfTheDatabaseInSmallSteps(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	frames := map[string][]byte{}
	for number := range 2*moveBatch + 3 {
		file := h.film("film", nil)
		frames[file.ID] = asJPEG(t, leftRedRightBlue(16+number, 8))
		h.keepInDatabase(file.ID, frames[file.ID])
	}
	for step := 1; ; step++ {
		areLeft, err := h.service.movePreviews(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if moved := len(h.previews()); moved != min(step*moveBatch, len(frames)) || moved+h.count("SELECT count(*) FROM file_thumbnails") != len(frames) {
			t.Fatalf("after step %d there are %d files", step, moved)
		}
		for id, frame := range frames {
			h.wantPreview(id, frame)
		}
		if !areLeft {
			break
		}
	}
	h.sweep()
	for id, frame := range frames {
		h.wantPreview(id, frame)
	}
}

func TestAnOldPreviewDoesNotReplaceANewOne(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	old, late := asJPEG(t, leftRedRightBlue(8, 8)), asJPEG(t, leftRedRightBlue(9, 9))
	file := h.film("film", nil)
	h.keepInDatabase(file.ID, old)
	readAt := time.Time{}
	if err := h.fixture.Dependencies.Database.QueryRow(t.Context(), "SELECT created_at FROM file_thumbnails").Scan(&readAt); err != nil {
		t.Fatal(err)
	}
	h.want(h.addPreview(file.ID, late), http.StatusNoContent)
	if err := h.service.savePreview(t.Context(), uuid.MustParse(file.ID), old, &readAt); !errors.Is(err, errOutdated) {
		t.Fatalf("savePreview() = %v", err)
	}
	h.wantPreview(file.ID, late)
	h.want(h.addPreview(file.ID, old), http.StatusNoContent)
	h.wantPreview(file.ID, old)
	h.onlyPreview()
	if left := h.count("SELECT count(*) FROM file_thumbnails"); left != 0 {
		t.Fatalf("%d previews are left in the database", left)
	}
}

func TestALostPreviewIsMadeAgainOrLeftOut(t *testing.T) {
	t.Parallel()
	for name, lose := range map[string]func(path string) error{
		"gone":    os.Remove,
		"damaged": func(path string) error { return os.WriteFile(path, []byte("no picture"), contentMode) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			picture := h.store("a.png", asPNG(t, leftRedRightBlue(80, 40)))
			h.thumbnail(picture)
			if err := lose(h.onlyPreview()); err != nil {
				t.Fatal(err)
			}
			h.thumbnail(picture)
			h.sweep()
			h.thumbnail(picture)
			h.onlyPreview()
			h.want(h.remove("/files/"+picture.ID), http.StatusNoContent)

			film := h.film("film", asJPEG(t, leftRedRightBlue(8, 8)))
			if err := lose(h.onlyPreview()); err != nil {
				t.Fatal(err)
			}
			h.want(h.get("/files/"+film.ID+"/thumbnail"), http.StatusNotFound)
			if h.file(film.ID).HasThumbnail {
				t.Error("a film without its preview still promises one")
			}
		})
	}
}

func TestPreviewsOutliveAMissingDisk(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	frame := asJPEG(t, leftRedRightBlue(8, 8))
	film, older := h.film("film", frame), h.film("older", nil)
	h.keepInDatabase(older.ID, frame)
	comeBack := h.takeDiskAway()
	h.want(h.get("/files/"+film.ID+"/thumbnail"), http.StatusServiceUnavailable)
	h.wantPreview(older.ID, frame)
	if _, err := h.service.movePreviews(t.Context()); !errors.Is(err, errAway) {
		t.Fatalf("movePreviews() = %v", err)
	}
	comeBack()
	h.wantPreview(film.ID, frame)
	h.wantPreview(older.ID, frame)
}

func TestAPreviewGoesWithItsFile(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	frame := asJPEG(t, leftRedRightBlue(8, 8))
	deleted := h.film("deleted", frame)
	h.want(h.remove("/files/"+deleted.ID), http.StatusNoContent)
	cancelled := h.create(map[string]any{"name": "cancelled", "sizeBytes": 10})
	h.want(h.addPreview(cancelled.ID, frame), http.StatusNoContent)
	h.want(h.remove("/uploads/"+cancelled.ID), http.StatusNoContent)
	if left := h.previews(); len(left) != 0 {
		t.Fatalf("%v are left", left)
	}

	kept := h.film("kept", frame)
	arriving, orphan := uuid.New(), uuid.New()
	h.service.expect(arriving)
	for _, id := range []uuid.UUID{arriving, orphan} {
		if err := os.WriteFile(h.path(previewName(id)), frame, contentMode); err != nil {
			t.Fatal(err)
		}
	}
	h.sweep()
	h.wantPreview(kept.ID, frame)
	h.wantOnDisk(previewName(arriving), true)
	h.wantOnDisk(previewName(orphan), false)
}

func TestABackupHasThePreviewOfTheHub(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.film("film", asJPEG(t, leftRedRightBlue(8, 8)))
	h.sweep()
	vault, err := backup.OpenVault(filepath.Join(t.TempDir(), "backups"))
	if err != nil {
		t.Fatal(err)
	}
	defer vault.Close()
	place := backup.Place{DatabaseURL: h.fixture.Dependencies.Database.Config().ConnString(), FilesDir: h.directory}
	saved, err := vault.Save(t.Context(), place, backup.Request{Version: "test", Now: h.clock.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if added := strings.Join(saved.Added, " "); saved.Files != 1 || len(saved.Added) != 2 {
		t.Fatalf("the backup has %d files and added %s", saved.Files, added)
	}
}
