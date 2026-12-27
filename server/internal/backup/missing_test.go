package backup

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
)

type fourFiles struct {
	keptPlace
	photo, letter, film, half uuid.UUID
}

func newFourFiles(t *testing.T) fourFiles {
	t.Helper()
	place := fourFiles{keptPlace: newKeptPlace(t), half: startedID}
	place.addNote(t, "from the backup")
	place.photo, place.letter, place.film = place.addFile(t, "a photo"), place.addFile(t, "a letter"), place.addFile(t, "a film")
	place.run(t, "INSERT INTO files (id, device_id, name, size_bytes, received_bytes) VALUES ($1, 'nPHONE1CNTRL', 'half.bin', 100, 4)", place.half)
	place.write(t, place.half.String(), "half")
	return place
}

func cutInside(t *testing.T, saved []byte, name string) []byte {
	t.Helper()
	start, size := positionOf(t, saved, name)
	return saved[:start+size/2]
}

func withoutHeaderOf(t *testing.T, saved []byte, name string) []byte {
	t.Helper()
	start, _ := positionOf(t, saved, name)
	changed := bytes.Clone(saved)
	changed[start-sizeOfHeader] ^= 0x20
	return changed
}

const sizeOfHeader = 512

func TestADamagedFileInACompleteBackupCostsOnlyThisFile(t *testing.T) {
	t.Parallel()
	source, target := newFourFiles(t), newPlace(t)
	target.addNote(t, "still here")
	saved := source.save(t)
	before := target.contents(t)
	partOf := func(id uuid.UUID) string { return filesPart + id.String() }

	for name, broken := range map[string]struct {
		content []byte
		lost    []uuid.UUID
	}{
		"a changed byte":                {flipped(t, saved, partOf(source.letter)), []uuid.UUID{source.letter}},
		"a changed byte in half a file": {flipped(t, saved, partOf(source.half)), []uuid.UUID{source.half}},
		"a part that is not there":      {withoutEntry(t, saved, partOf(source.letter)), []uuid.UUID{source.letter}},
		"cut inside a file":             {cutInside(t, saved, partOf(source.letter)), []uuid.UUID{source.letter, source.film}},
		"a header that is not readable": {withoutHeaderOf(t, saved, partOf(source.film)), []uuid.UUID{source.film}},
	} {
		t.Run(name, func(t *testing.T) {
			target.leave(t)
			var missing *MissingError
			if err := restore(t.Context(), target, broken.content, true); !errors.As(err, &missing) || missing.Count != len(broken.lost) {
				t.Fatalf("Restore() = %v, want the names of %d files", err, len(broken.lost))
			}
			wantSame(t, target.contents(t), before)
			target.wantNoLeftovers(t)

			server := newEmptyPlace(t)
			restored, err := Restore(t.Context(), server.Place, bytes.NewReader(broken.content), Options{WithoutMissing: true})
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(sortedIDs(restored.Lost), sortedIDs(broken.lost)) || restored.Files != 4-len(broken.lost) {
				t.Fatalf("Restore() = %+v, want %v lost", restored, broken.lost)
			}
			want := withoutVault(source.files(t))
			for _, id := range broken.lost {
				delete(want, id.String())
			}
			wantSame(t, server.files(t), want)
			if notes := server.list(t, "SELECT body FROM notes"); !slices.Equal(notes, []string{"from the backup"}) {
				t.Fatalf("notes = %q", notes)
			}
			server.wantNoLeftovers(t)
		})
	}
}

func sortedIDs(ids []uuid.UUID) []string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		names = append(names, id.String())
	}
	slices.Sort(names)
	return names
}

func TestADamagedFileThatTheHubStillHasIsNotLost(t *testing.T) {
	t.Parallel()
	place := newFourFiles(t)
	saved := place.save(t)
	place.keep(t, savedAt, "")
	place.removeFile(t, place.film)
	place.write(t, place.film.String(), "no film")
	place.leave(t)
	broken := cutInside(t, saved, filesPart+place.letter.String())
	restored, err := Restore(t.Context(), place.Place, bytes.NewReader(broken), Options{Replace: true, WithoutMissing: true})
	if err != nil || len(restored.Lost) != 0 || restored.Files != 4 {
		t.Fatalf("Restore() = %+v, %v", restored, err)
	}
	if letter, film := place.content(t, place.letter), place.content(t, place.film); letter != "a letter" || film != "a film" {
		t.Fatalf("the letter is %q and the film is %q", letter, film)
	}
}

func TestADamagedPreviewInACompleteBackupStopsNothing(t *testing.T) {
	t.Parallel()
	source, target := newKeptPlace(t), newEmptyPlace(t)
	preview := source.addPreview(t, source.addFile(t, "a photo"), "a small photo")
	broken := flipped(t, source.save(t), filesPart+preview.String())
	restored, err := Restore(t.Context(), target.Place, bytes.NewReader(broken), Options{})
	if err != nil || len(restored.Lost) != 0 || restored.Files != 1 {
		t.Fatalf("Restore() = %+v, %v", restored, err)
	}
	if _, there := target.files(t)[previewName(preview)]; there {
		t.Fatal("a damaged preview came back")
	}
}

func TestADamagedTableStopsARestoreAndIsCalledDamaged(t *testing.T) {
	t.Parallel()
	source, target := newKeptPlace(t), newPlace(t)
	for range 40 {
		source.addNote(t, strings.Repeat(uuid.NewString()+"\t", 20))
	}
	saved := source.save(t)
	start, size := positionOf(t, saved, "database/notes/1")
	before := target.contents(t)
	for place := start + 20; place < start+size; place += size / 9 {
		broken := bytes.Clone(saved)
		broken[place] ^= 0x04
		target.leave(t)
		_, err := Restore(t.Context(), target.Place, bytes.NewReader(broken), Options{Replace: true, WithoutMissing: true})
		if !errors.Is(err, ErrDamaged) || !strings.Contains(err.Error(), "notes") {
			t.Fatalf("Restore() = %v, want that the table notes is damaged", err)
		}
	}
	wantSame(t, target.contents(t), before)
	target.wantNoLeftovers(t)
}

func TestACopyWithADamagedFileIsWrittenWithoutIt(t *testing.T) {
	t.Parallel()
	place := newFourFiles(t)
	kept := place.keep(t, savedAt, "")
	place.damage(t, contentName(digestOf([]byte("a letter"))))
	var output bytes.Buffer
	if _, err := place.vault.Export(t.Context(), kept.Name, &output, false); !errors.As(err, new(*MissingError)) {
		t.Fatalf("Export() = %v, want that a file is missing", err)
	}
	output.Reset()
	exported, err := place.vault.Export(t.Context(), kept.Name, &output, true)
	if err != nil || exported.Files != 2 || !slices.Equal(exported.Lost, []uuid.UUID{place.letter}) {
		t.Fatalf("Export() = %+v, %v", exported, err)
	}
	server := newEmptyPlace(t)
	restored, err := Restore(t.Context(), server.Place, &output, Options{})
	if err != nil || restored.Files != 2 {
		t.Fatalf("Restore() = %+v, %v", restored, err)
	}
}

func TestAnErrorAboutMissingFilesNamesThemWhenItCan(t *testing.T) {
	t.Parallel()
	for want, missing := range map[string]MissingError{
		"the content of 2 files of this backup is not here or damaged":          {Count: 2},
		"the content of 2 files of this backup is not here or damaged: a, b":    {Count: 2, Names: []string{"a", "b"}},
		"the content of 3 files of this backup is not here or damaged: a, b, …": {Count: 3, Names: []string{"a", "b"}},
	} {
		if got := missing.Error(); got != want {
			t.Errorf("Error() = %q, want %q", got, want)
		}
	}
}
