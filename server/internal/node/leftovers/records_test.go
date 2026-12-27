//go:build darwin || linux

package leftovers

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func openRecords(t *testing.T, directory string) *Records {
	t.Helper()
	state, err := os.OpenRoot(directory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = state.Close() })
	return OpenRecords(state)
}

func foldersIn(t *testing.T, records *Records, now time.Time) []string {
	t.Helper()
	kept, err := records.List(now)
	if err != nil {
		t.Fatal(err)
	}
	folders := make([]string, 0, len(kept))
	for _, one := range kept {
		folders = append(folders, one.Folder)
	}
	return folders
}

func TestWhatWasRemovedIsKnownForThirtyDays(t *testing.T) {
	t.Parallel()
	directory, now := t.TempDir(), time.Now()
	records := openRecords(t, directory)
	for _, one := range []Removed{{Folder: "/a", RemovedAt: now.Add(-29 * 24 * time.Hour)}, {Folder: "/b", RemovedAt: now}, {Folder: "/a", RemovedAt: now.Add(-time.Hour)}} {
		if err := records.Keep(one); err != nil {
			t.Fatal(err)
		}
	}
	again := openRecords(t, directory)
	if got := foldersIn(t, again, now); !slices.Equal(got, []string{"/b", "/a"}) {
		t.Fatalf("after a restart the list is %q", got)
	}
	if got := foldersIn(t, again, now.Add(30*24*time.Hour-30*time.Minute)); !slices.Equal(got, []string{"/b"}) {
		t.Fatalf("after 30 days the list is %q", got)
	}
	if err := again.Drop("/b"); err != nil {
		t.Fatal(err)
	}
	if got := foldersIn(t, records, now); !slices.Equal(got, []string{"/a"}) {
		t.Fatalf("after one came back the list is %q", got)
	}
}

func TestAListThatIsFullOrBrokenTakesNothingMore(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	records := openRecords(t, directory)
	for index := range mostRecords {
		if err := records.Keep(Removed{Folder: fmt.Sprintf("/%d", index), RemovedAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	if err := records.Keep(Removed{Folder: "/more", RemovedAt: time.Now()}); err == nil {
		t.Fatal("a full list forgets something")
	}
	if err := os.WriteFile(filepath.Join(directory, recordsFile), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := records.Keep(Removed{Folder: "/more", RemovedAt: time.Now()}); err == nil {
		t.Fatal("a broken list is written over")
	}
}
