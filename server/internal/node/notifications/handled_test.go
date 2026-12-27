package notifications

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func titlesReadIn(t *testing.T, folder string, now time.Time) []string {
	t.Helper()
	posts, _, _ := watchWith(t, "works", time.Minute, handledIn(folder, now))
	var titles []string
	for _, post := range posts {
		titles = append(titles, post.title)
	}
	return titles
}

func TestWhatWasShownWhileTheAppWasClosedIsSentOnce(t *testing.T) {
	folder := filepath.Join(t.TempDir(), folderOfTheApp)
	seen, closed := time.UnixMilli(1700000000000), time.UnixMilli(1700000090000)
	for _, start := range []struct {
		name string
		now  time.Time
		want []string
	}{
		{"the first start", seen, []string{"Ann"}},
		{"after a while without the app", closed, []string{"Eve", "Ann"}},
		{"once more", closed.Add(time.Minute), []string{"Ann"}},
	} {
		if got := titlesReadIn(t, folder, start.now); !slices.Equal(got, start.want) {
			t.Fatalf("%s sent %q, want %q", start.name, got, start.want)
		}
	}
}

func TestNothingOldIsSentAfterMirroringWasOff(t *testing.T) {
	folder := t.TempDir()
	titlesReadIn(t, folder, time.UnixMilli(1700000000000))
	executor, _ := keptIn(t, folder)
	executor.SwitchedOff()
	if got := titlesReadIn(t, folder, time.UnixMilli(1700000090000)); !slices.Equal(got, []string{"Ann"}) {
		t.Fatalf("sent %q", got)
	}
}

func TestADamagedMemoryCountsAsTheFirstStart(t *testing.T) {
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, handledName), []byte("2023-"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := titlesReadIn(t, folder, time.UnixMilli(1700000090000)); !slices.Equal(got, []string{"Ann"}) {
		t.Fatalf("sent %q", got)
	}
	if until, err := handledIn(folder, time.Time{}).load(); err != nil || until.IsZero() {
		t.Fatalf("remembers %s, %v", until, err)
	}
}
