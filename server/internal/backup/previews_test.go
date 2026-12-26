package backup

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/database"
)

func (p keptPlace) addPreview(t *testing.T, file uuid.UUID, content string) uuid.UUID {
	t.Helper()
	id := uuid.New()
	p.run(t, "UPDATE files SET has_thumbnail = true, preview_id = $1, preview_bytes = $2, preview_sha256 = decode($3, 'hex') WHERE id = $4",
		id, len(content), digestOf([]byte(content)), file)
	p.write(t, previewName(id), content)
	return id
}

func TestAPreviewIsSavedOnceAndComesBack(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	photo := place.addFile(t, "a photo")
	preview := place.addPreview(t, photo, "a small photo")
	first := place.keep(t, night(0), "")
	if first.Files != 1 || len(first.Added) != 2 {
		t.Fatalf("the first backup is %+v", first)
	}
	film := place.addPreview(t, place.addFile(t, "a film"), "a frame of the film")
	if second := place.keep(t, night(1), ""); len(second.Added) != 2 {
		t.Fatalf("the second backup added %q", second.Added)
	}
	if size, err := place.vault.Size(night(1)); err != nil || size > 2*(first.Size+4096) {
		t.Fatalf("the backups take %d bytes of their own, %v", size, err)
	}
	third := place.keep(t, night(2), "")
	before := place.hubPlace.contents(t)

	copies := openVault(t, filepath.Join(t.TempDir(), "copies"))
	if err := copyOf(t, copies, &vaultSource{vault: place.vault}, third.Kept); err != nil {
		t.Fatal(err)
	}
	var streamed, exported bytes.Buffer
	if summary, err := Save(t.Context(), place.Place, &streamed, "test", savedAt); err != nil || summary.Files != 2 {
		t.Fatalf("Save() = %+v, %v", summary, err)
	}
	if summary, err := copies.Export(t.Context(), third.Name, &exported, false); err != nil || summary.Files != 2 {
		t.Fatalf("Export() = %+v, %v", summary, err)
	}
	for way, whole := range map[string]io.Reader{"streamed": &streamed, "exported from a copy": &exported} {
		server := newEmptyPlace(t)
		restored, err := Restore(t.Context(), server.Place, whole, Options{})
		if err != nil || restored.Files != 2 {
			t.Fatalf("%s: Restore() = %+v, %v", way, restored, err)
		}
		wantSame(t, server.contents(t), before)
		wantSame(t, server.files(t), withoutVault(place.files(t)))
	}

	for _, id := range []uuid.UUID{preview, film} {
		if err := os.Remove(filepath.Join(place.FilesDir, previewName(id))); err != nil {
			t.Fatal(err)
		}
	}
	place.leave(t)
	if restored, err := place.restore(t, third.Name, Options{Replace: true}); err != nil || restored.Files != 2 {
		t.Fatalf("Restore() = %+v, %v", restored, err)
	}
	if files := place.files(t); files[previewName(preview)] != "a small photo" || files[previewName(film)] != "a frame of the film" {
		t.Errorf("after the restore the files are %v", files)
	}
}

func withoutVault(files map[string]string) map[string]string {
	delete(files, vaultName)
	return files
}

func TestALostPreviewStopsNoBackup(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	photo, letter := place.addFile(t, "a photo"), place.addFile(t, "a letter")
	lost, damaged := place.addPreview(t, photo, "a small photo"), place.addPreview(t, letter, "a small letter")
	whole := place.keep(t, night(0), "")
	for _, content := range []string{"a small photo", "a small letter"} {
		place.damage(t, contentName(digestOf([]byte(content))))
	}
	if err := os.Remove(filepath.Join(place.FilesDir, previewName(lost))); err != nil {
		t.Fatal(err)
	}
	if saved, err := Save(t.Context(), place.Place, io.Discard, "test", savedAt); err != nil || saved.Files != 2 || len(saved.Lost) != 0 {
		t.Fatalf("Save() = %+v, %v", saved, err)
	}
	copies := openVault(t, filepath.Join(t.TempDir(), "copies"))
	if err := copyOf(t, copies, &vaultSource{vault: place.vault}, whole.Kept); err != nil {
		t.Fatalf("a damaged preview stops a copy: %v", err)
	}
	if isWhole, err := copies.IsWhole(whole.Name); !isWhole || err != nil {
		t.Fatalf("IsWhole() = %v, %v", isWhole, err)
	}
	if found, err := place.vault.ExamineContents(t.Context(), always); err != nil || len(found) != 2 {
		t.Fatalf("the hub finds %q, %v", found, err)
	}
	if saved := place.keep(t, night(1), ""); saved.Files != 2 || len(saved.Lost) != 0 || len(saved.Added) != 0 {
		t.Fatalf("a backup without previews is %+v", saved)
	}

	var exported bytes.Buffer
	if summary, err := place.vault.Export(t.Context(), whole.Name, &exported, false); err != nil || summary.Files != 2 || len(summary.Lost) != 0 {
		t.Fatalf("Export() = %+v, %v", summary, err)
	}
	server := newEmptyPlace(t)
	if _, err := Restore(t.Context(), server.Place, &exported, Options{}); err != nil {
		t.Fatal(err)
	}
	place.leave(t)
	if restored, err := place.restore(t, whole.Name, Options{Replace: true}); err != nil || restored.Files != 2 || len(restored.Lost) != 0 {
		t.Fatalf("Restore() = %+v, %v", restored, err)
	}
	place.write(t, previewName(damaged), "a small letter")
	if saved := place.keep(t, night(2), ""); !slices.Equal(saved.Added, []string{digestOf([]byte("a small letter"))}) {
		t.Fatalf("a preview that is whole again adds %q", saved.Added)
	}
}

func (p keptPlace) goBackBefore(t *testing.T, migration int64) {
	t.Helper()
	applied, err := database.AppliedVersions(t.Context(), p.pool)
	if err != nil || !slices.Contains(applied, migration) {
		t.Fatalf("the test needs the migration %d among %v, %v", migration, applied, err)
	}
	p.run(t, "DROP SCHEMA public CASCADE")
	p.run(t, "CREATE SCHEMA public")
	before := slices.DeleteFunc(applied, func(version int64) bool { return version >= migration })
	if err := database.MigrateLike(t.Context(), p.pool.Config().ConnConfig, before); err != nil {
		t.Fatal(err)
	}
	p.write(t, markerName, p.storeID(t))
}

func TestABackupFromBeforeBringsItsPreviews(t *testing.T) {
	t.Parallel()
	place, server := newKeptPlace(t), newEmptyPlace(t)
	place.goBackBefore(t, 20261226000054)
	photo := place.addFile(t, "a photo")
	place.run(t, "INSERT INTO file_thumbnails (file_id, content, created_at) VALUES ($1, 'a small photo', now())", photo)
	place.run(t, "ALTER TABLE files DROP COLUMN preview_id, DROP COLUMN preview_bytes, DROP COLUMN preview_sha256")
	place.run(t, "ALTER TABLE device_configs DROP COLUMN character")
	place.run(t, "DELETE FROM goose_db_version WHERE version_id >= 20261226000054")
	saved := place.keep(t, savedAt, "")
	var exported bytes.Buffer
	if _, err := place.vault.Export(t.Context(), saved.Name, &exported, false); err != nil {
		t.Fatal(err)
	}
	if restored, err := Restore(t.Context(), server.Place, &exported, Options{}); err != nil || restored.Files != 1 {
		t.Fatalf("Restore() = %+v, %v", restored, err)
	}
	if previews := server.list(t, "SELECT convert_from(content, 'UTF8') FROM file_thumbnails JOIN files ON files.id = file_id AND preview_id IS NULL"); strings.Join(previews, ",") != "a small photo" {
		t.Fatalf("the previews came back as %q", previews)
	}
}
