package room

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const block = 64 << 10

func write(t *testing.T, size int, path ...string) string {
	t.Helper()
	file := filepath.Join(path...)
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, make([]byte, size), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

func fromNowOn(t *testing.T) time.Time {
	t.Helper()
	since := time.Now()
	probe := filepath.Join(t.TempDir(), "probe")
	until.True(t, "a file that counts as new", func() bool {
		_ = os.Remove(probe)
		details, err := os.Lstat(write(t, 1, probe))
		return err == nil && bornAfter(since, probe, details)
	})
	return since
}

func TestTheFolderWithTheNewFilesIsFound(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	write(t, 100*block, home, "machines", "old.disk")
	since := fromNowOn(t)
	reports := filepath.Join(home, "Library", "Browser", "reports")
	for number := range 40 {
		write(t, block, reports, fmt.Sprintf("%d.dmp", number))
	}
	if err := os.Link(filepath.Join(reports, "0.dmp"), filepath.Join(reports, "again.dmp")); err != nil {
		t.Fatal(err)
	}
	write(t, 3*block, home, "Library", "other", "new")
	write(t, 5*block, home, "project", "new")
	write(t, 90*block, home, "Documents", "asked about")
	if err := os.WriteFile(filepath.Join(home, "machines", "old.disk"), make([]byte, 100*block), 0o600); err != nil {
		t.Fatal(err)
	}
	found, err := newestIn(t.Context(), home, []string{filepath.Join(home, "Documents")}, since)
	if err != nil || found.Folder != reports || found.Bytes != 40*block {
		t.Errorf("it found %+v, %v, want %d bytes in %s", found, err, 40*block, reports)
	}
}

func TestAFolderWhoseFoldersAllGrewIsNamedItself(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	for _, name := range []string{"one", "two", "three"} {
		write(t, 4*block, home, "builds", name, "file")
	}
	found, err := newestIn(t.Context(), home, nil, time.Now().Add(-time.Hour))
	if want := filepath.Join(home, "builds"); err != nil || found.Folder != want || found.Bytes != 12*block {
		t.Errorf("it found %+v, %v, want %s", found, err, want)
	}
}

func TestASearchThatWasCutOffNamesNothing(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	write(t, block, home, "folder", "file")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := newestIn(ctx, home, nil, time.Now().Add(-time.Hour)); !errors.Is(err, context.Canceled) {
		t.Errorf("it ends with %v", err)
	}
}

func TestOnlyALowDiskIsSearchedAndOnceADay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var free, searches, grown atomic.Int64
		free.Store(400)
		grown.Store(72 * gigabyte)
		watcher := New()
		watcher.places = func(context.Context, string) []place { return []place{{folder: "/home/me", role: nodelink.DiskHome}} }
		watcher.measure = func(string) (diskspace.Space, error) {
			return diskspace.Space{Free: free.Load() * gigabyte, Total: 500 * gigabyte}, nil
		}
		watcher.freeable = func(context.Context, string) (int64, bool) { return 0, false }
		watcher.growth.search = func(_ context.Context, since time.Time) (Grown, error) {
			searches.Add(1)
			return Grown{Folder: "/home/me/reports", Bytes: grown.Load(), Since: since}, nil
		}
		var isAsked atomic.Bool
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go watcher.FindWhatGrew(ctx, isAsked.Load)
		for _, step := range []struct {
			name     string
			change   func()
			passes   time.Duration
			searches int64
			hasGrown bool
		}{
			{name: "enough space", change: func() { isAsked.Store(true) }, passes: 48 * time.Hour},
			{name: "low, but nobody may ask", change: func() { free.Store(11); isAsked.Store(false) }, passes: time.Hour},
			{name: "low", change: func() { isAsked.Store(true) }, passes: 20 * time.Hour, searches: 1, hasGrown: true},
			{name: "still low the next day", change: func() {}, passes: 10 * time.Hour, searches: 2, hasGrown: true},
			{name: "only a little is new", change: func() { grown.Store(gigabyte) }, passes: 24 * time.Hour, searches: 3},
			{name: "enough space again", change: func() { free.Store(300); grown.Store(72 * gigabyte) }, passes: 48 * time.Hour, searches: 3},
		} {
			step.change()
			var disks []nodelink.Disk
			for range step.passes / (5 * time.Minute) {
				until.StillAfter(5 * time.Minute)
				var err error
				if disks, err = watcher.Look(t.Context()); err != nil {
					t.Fatal(err)
				}
			}
			if _, isKnown := watcher.Grown(); searches.Load() != step.searches || isKnown != step.hasGrown || disks[0].HasGrown != step.hasGrown {
				t.Errorf("%s: %d searches, want %d, and the report is %+v", step.name, searches.Load(), step.searches, disks[0])
			}
		}
	})
}
