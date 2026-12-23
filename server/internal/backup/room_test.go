package backup

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func keptOn(reason string, days ...int) []Kept {
	var kept []Kept
	for _, day := range days {
		kept = append(kept, Kept{Name: nameOf(night(day), reason), Reason: reason, CreatedAt: night(day)})
	}
	return kept
}

func TestWhichBackupsGo(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		kept  []Kept
		count int
		made  string
		now   time.Time
		want  []Kept
	}{
		"nothing kept":                      {nil, 7, "", night(9), nil},
		"as many as wanted":                 {keptOn("", 3, 2, 1), 3, "", night(3), nil},
		"the oldest first":                  {keptOn("", 5, 4, 3, 2, 1), 3, "", night(5), keptOn("", 1, 2)},
		"never less than two":               {keptOn("", 3, 2, 1), 0, "", night(3), keptOn("", 1)},
		"not the one just made":             {keptOn("", 5, 4, 3, 1), 2, nameOf(night(1), ""), night(5), keptOn("", 3)},
		"not the last one before an update": {slices.Concat(keptOn("", 9, 8, 7), keptOn(BeforeUpdate, 6, 5)), 2, "", night(9), slices.Concat(keptOn(BeforeUpdate, 5), keptOn("", 7))},
		"an update long ago":                {slices.Concat(keptOn("", 30, 29), keptOn(BeforeUpdate, 6)), 2, "", night(30), keptOn(BeforeUpdate, 6)},
	} {
		if got := surplusOf(test.kept, test.count, test.made, test.now); !slices.Equal(got, test.want) {
			t.Errorf("%s: %v goes, want %v", name, got, test.want)
		}
	}
}

func TestABackupFromTheFutureGoesFirst(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	for _, year := range []int{2990, 2991} {
		place.keep(t, time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC), "")
	}
	first, second := place.keep(t, night(1), ""), place.keep(t, night(2), "")
	place.tidy(t, 2, night(2))
	place.wantNames(t, night(2), second.Name, first.Name)
}

func TestTheContentOfADeletedFileStaysAsLongAsABackupNamesIt(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	photo := place.addFile(t, "a photo")
	place.addFile(t, "a letter")
	place.keep(t, night(0), "")
	place.removeFile(t, photo)
	place.keep(t, night(1), "")
	place.tidy(t, 2, night(1))
	if stored := place.contents(t); len(stored) != 2 {
		t.Fatalf("stored %q, want both", stored)
	}
	place.keep(t, night(2), "")
	place.tidy(t, 2, night(2))
	if stored := place.contents(t); !slices.Equal(stored, []string{digestOf([]byte("a letter"))}) {
		t.Fatalf("stored %q, want the letter", stored)
	}
}

func TestAFullDiskCostsTheOldestBackupsButNotTheLastTwo(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	var made []Saved
	for number := range 4 {
		made = append(made, place.keep(t, night(number), ""))
	}
	const needed = 100 << 20
	place.vault.measure = fakeDisk{free: func() int64 {
		return reservedBytes + int64(4-len(place.names(t, night(4))))*needed/2
	}}.measure
	saved, err := place.vault.Save(t.Context(), place.Place, Request{Version: "test", Now: night(4)})
	if err != nil {
		t.Fatal(err)
	}
	place.wantNames(t, night(4), saved.Name, made[3].Name, made[2].Name, made[1].Name)

	place.vault.measure = fakeDisk{free: func() int64 { return reservedBytes - 5<<20 }}.measure
	var full *NoRoomError
	if _, err := place.vault.Save(t.Context(), place.Place, Request{Version: "test", Now: night(5)}); !errors.As(err, &full) || full.Missing < 5<<20 {
		t.Fatalf("Save() on a full disk = %v", err)
	}
	place.wantNames(t, night(5), saved.Name, made[3].Name)
}

func TestADiskThatFillsUpWhileABackupIsWrittenKeepsItsReserve(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	measured := 0
	place.vault.measure = fakeDisk{free: func() int64 {
		measured++
		if measured > 1 {
			return reservedBytes - 1
		}
		return 10 << 30
	}}.measure
	_, err := place.vault.Save(t.Context(), place.Place, Request{Version: "test", Now: savedAt})
	if !errors.As(err, new(*NoRoomError)) || !strings.Contains(err.Error(), "MB are missing") {
		t.Fatalf("Save() = %v", err)
	}
	if left, err := filepath.Glob(filepath.Join(HubVault(place.FilesDir), "*"+partSuffix)); err != nil || len(left) > 0 {
		t.Fatalf("left behind: %q, %v", left, err)
	}
}

func TestUploadsGetTheRoomOfOldBackups(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	video := place.addFile(t, strings.Repeat("a video ", 1000))
	place.keep(t, night(0), "")
	place.removeFile(t, video)
	first, second := place.keep(t, night(1), ""), place.keep(t, night(2), "")
	releasable, err := place.vault.Releasable(night(2))
	if err != nil || releasable < 8000 || releasable > 8000+first.Size*2 {
		t.Fatalf("Releasable() = %d, %v", releasable, err)
	}
	place.vault.measure = fakeDisk{free: func() int64 { return 0 }}.measure
	if err := place.vault.Release(t.Context(), 1<<40, night(2)); err != nil {
		t.Fatal(err)
	}
	place.wantNames(t, night(2), second.Name, first.Name)
	if stored := place.contents(t); len(stored) != 0 {
		t.Fatalf("stored %q", stored)
	}
	if releasable, err := place.vault.Releasable(night(2)); err != nil || releasable != 0 {
		t.Fatalf("Releasable() = %d, %v after everything was released", releasable, err)
	}
}

func TestLeftoversOfAKilledBackupAreRemoved(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	vault := HubVault(place.FilesDir)
	orphan := digestOf([]byte("nobody names it"))
	for _, name := range []string{nameOf(night(0), "") + partSuffix, contentName(orphan), contentName(orphan) + partSuffix} {
		if err := os.WriteFile(filepath.Join(vault, name), []byte("private"), entryMode); err != nil {
			t.Fatal(err)
		}
	}
	saved := place.keep(t, night(0), "")
	place.tidy(t, 7, night(0))
	place.wantNames(t, night(0), saved.Name)
	if left, err := filepath.Glob(filepath.Join(vault, "*"+partSuffix)); err != nil || len(left) > 0 {
		t.Fatalf("left behind: %q, %v", left, err)
	}
	if stored := place.contents(t); len(stored) != 0 {
		t.Fatalf("stored %q", stored)
	}
}
