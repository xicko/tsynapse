//go:build unix

package explorer

import (
	"archive/zip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/servers/serverstest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func zipOf(items []nodelink.ExplorerSpot, folder, name string) nodelink.ExplorerNewJob {
	to := home(folder)
	return nodelink.ExplorerNewJob{Key: name, Kind: jobZip, Items: items, To: &to, Name: name}
}

func (b *bench) unpacked(path string) map[string]string {
	b.Helper()
	archive, err := zip.OpenReader(filepath.Join(b.home, path))
	if err != nil {
		b.Fatal(err)
	}
	defer func() { _ = archive.Close() }()
	inside := map[string]string{}
	for _, entry := range archive.File {
		opened, err := entry.Open()
		if err != nil {
			b.Fatal(err)
		}
		content, err := io.ReadAll(opened)
		if err := errors.Join(err, opened.Close()); err != nil {
			b.Fatalf("%s: %v", entry.Name, err)
		}
		inside[entry.Name] = string(content)
	}
	return inside
}

func (b *bench) wantInside(path string, want ...string) map[string]string {
	b.Helper()
	inside := b.unpacked(path)
	var names []string
	for name := range inside {
		names = append(names, name)
	}
	slices.Sort(names)
	if !slices.Equal(names, want) {
		b.Errorf("%s holds %q, want %q", path, names, want)
	}
	return inside
}

func TestFilesArePackedWithTheirFolders(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("Trip/a.txt", "Trip/deep/b.txt", "Trip/empty/", "other/a.txt", "a.txt", "Pictures/old.zip")
	b.link("a.txt", "Trip/short")
	if err := os.WriteFile(filepath.Join(b.home, "Trip", "caf\xe9"), []byte("old"), 0o640); err != nil {
		t.Skip("this disk takes no name that is not UTF-8")
	}
	told := b.work(zipOf([]nodelink.ExplorerSpot{home("Trip"), home("a.txt"), home("other/a.txt")}, "Pictures", "old.zip"))
	if told.State != jobDone || told.ProblemCount != 0 || told.DoneFiles != 6 || *told.Files != 6 || told.DoneBytes != *told.Bytes || !told.CanUndo {
		t.Errorf("the job ended as %+v", told)
	}
	b.wantIn("Pictures", "old (2).zip", "old.zip")
	inside := b.wantInside("Pictures/old (2).zip", "Trip/", "Trip/a.txt", "Trip/caf\xe9", "Trip/deep/", "Trip/deep/b.txt", "Trip/empty/", "Trip/short", "a (2).txt", "a.txt")
	if inside["Trip/deep/b.txt"] != "Trip/deep/b.txt" || inside["a (2).txt"] != "other/a.txt" || inside["Trip/short"] != "a.txt" {
		t.Errorf("the zip holds %q", inside)
	}
	undone, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerUndo, nodelink.ExplorerJobID{ID: told.ID})
	if err != nil || b.ended(undone.ID).State != jobDone {
		t.Errorf("undoing it: %+v, %v", undone, err)
	}
	b.wantIn("Pictures", "old.zip")
}

func TestAZipTakesNothingClosedAlong(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write(".config/tsynapse/node.env", ".config/other/a", "hubs/hub.env", "hubs/b", "keys/.tsynapse-release/k")
	if err := syscall.Mkfifo(filepath.Join(b.home, ".config", "pipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	told := b.work(zipOf([]nodelink.ExplorerSpot{home(".config"), home("hubs"), home("keys")}, "", "all.zip"))
	if told.State != jobDone || told.ProblemCount != 4 || told.DoneFiles != 1 {
		t.Errorf("the job ended as %+v", told)
	}
	b.wantInside("all.zip", ".config/", ".config/other/", ".config/other/a", "keys/")

	told = b.work(zipOf([]nodelink.ExplorerSpot{home("hubs")}, "", "hubs.zip"))
	if told.State != jobFailed || slices.Contains(b.left(""), "hubs.zip") {
		t.Errorf("a zip of nothing ended as %+v", told)
	}
	for name, asked := range map[string]nodelink.ExplorerNewJob{
		"node.env": zipOf([]nodelink.ExplorerSpot{home("keys")}, "", "node.env"),
		"a/b.zip":  zipOf([]nodelink.ExplorerSpot{home("keys")}, "", "a/b.zip"),
	} {
		if _, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerStart, asked); !nodelink.HasCode(err, nodelink.CodeExplorerBadName) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if told := b.work(zipOf([]nodelink.ExplorerSpot{home("keys")}, ".config/tsynapse", "a.zip")); told.State != jobFailed {
		t.Errorf("a zip in the folder of tsynapse ended as %+v", told)
	}
}

func TestAZipBesideWhatItPacksLeavesItselfOut(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("Trip/a.txt")
	told := b.work(zipOf([]nodelink.ExplorerSpot{home("Trip")}, "Trip", "Trip.zip"))
	if told.State != jobDone || told.DoneFiles != 1 {
		t.Errorf("the job ended as %+v", told)
	}
	b.wantIn("Trip", "Trip.zip", "a.txt")
	b.wantInside("Trip/Trip.zip", "Trip/", "Trip/a.txt")
}

func TestAStoppedZipLeavesNothing(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	end := b.works()
	b.write("out/")
	big, err := os.Create(filepath.Join(b.home, "big"))
	if err == nil {
		err = errors.Join(big.Truncate(64<<30), big.Close())
	}
	if err != nil {
		t.Fatal(err)
	}
	started, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerStart, zipOf([]nodelink.ExplorerSpot{home("big")}, "out", "big.zip"))
	if err != nil {
		t.Fatal(err)
	}
	until.True(t, "the zip to begin", func() bool { return len(b.left("out")) == 1 })
	end()
	if left := b.left("out"); len(left) != 0 {
		t.Errorf("a node that stops leaves %q", left)
	}
	b.works()
	until.True(t, "the zip to begin again", func() bool { return b.jobNow(started.ID).DoneBytes > 0 && len(b.left("out")) == 1 })
	if _, err := ask[struct{}](b, nodelink.MethodExplorerStop, nodelink.ExplorerJobID{ID: started.ID}); err != nil {
		t.Fatal(err)
	}
	until.True(t, "nothing to be left", func() bool { return len(b.left("out")) == 0 })
}

func TestFilesOfAServerArePackedOnTheComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("far/Trip/a.txt", "far/Trip/deep/b.txt", "far/Trip/node/node.env", "out/")
	b.link("a.txt", "far/Trip/short")
	place := b.keep(b.attic(serverstest.ServeSFTP(t, filepath.Join(b.home, "far"))))
	told := b.work(zipOf(far(place.ID, "Trip"), "out", "Trip.zip"))
	if told.State != jobDone || told.ProblemCount != 2 || told.DoneFiles != 2 {
		t.Errorf("the job ended as %+v", told)
	}
	inside := b.wantInside("out/Trip.zip", "Trip/", "Trip/a.txt", "Trip/deep/", "Trip/deep/b.txt")
	if !strings.HasSuffix(inside["Trip/deep/b.txt"], "b.txt") {
		t.Errorf("the zip holds %q", inside)
	}
	asked := zipOf(far(place.ID, "Trip"), "", "a.zip")
	asked.To.PlaceID = place.ID
	if _, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerStart, asked); !nodelink.HasCode(err, nodelink.CodeExplorerUnsupported) {
		t.Errorf("a zip on a server: %v", err)
	}
}

func TestAZipWaitsForItsServer(t *testing.T) {
	t.Parallel()
	for name, comesBack := range map[string]bool{"comes back": true, "stays away": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			if comesBack {
				b.pauses = forLong
			}
			content := noise(8, longFile)
			b.write("far/a.txt", "out/", "z.txt")
			b.put("far/big", content)
			place, gate := b.behindAGate(everyServer()["sftp"])
			b.works()
			gate.CutAfter(longFile / 2)
			started, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerStart, zipOf(append(far(place, "a.txt", "big"), home("z.txt")), "out", "all.zip"))
			if err != nil {
				t.Fatal(err)
			}
			if comesBack {
				until.True(t, "the zip to wait for the server", func() bool { return b.jobNow(started.ID).IsAway })
				gate.Open()
				b.wantDone("after the cut", b.ended(started.ID), 3)
				if inside := b.wantInside("out/all.zip", "a.txt", "big", "z.txt"); inside["big"] != string(content) {
					t.Error("the large file in the zip is not that of the server")
				}
				return
			}
			if told := b.ended(started.ID); told.State != jobFailed || told.ProblemCount == 0 || told.CanUndo {
				t.Errorf("the job ended as %+v", told)
			}
			if left := b.left("out"); len(left) != 0 {
				t.Errorf("%q is left", left)
			}
		})
	}
}

func TestAZipThatWasMadeIsNotTriedAgain(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("Trip/a.txt", "Pictures/")
	if err := syscall.Mkfifo(filepath.Join(b.home, "Trip", "pipe"), 0o600); err != nil {
		t.Skip("this disk takes no named pipe")
	}
	told := b.work(zipOf([]nodelink.ExplorerSpot{home("Trip")}, "Pictures", "Trip.zip"))
	if told.State != jobDone || told.ProblemCount != 1 || told.DoneFiles != 1 || *told.Files != 2 {
		t.Fatalf("the job ended as %+v", told)
	}
	if told.CanRetry {
		t.Error("a second try would find the zip and say that nothing is missing")
	}
	_, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerRetry, nodelink.ExplorerJobID{ID: told.ID})
	b.wantRefused("a second try", err, errNoRetry.Code)
	if now := b.jobNow(told.ID); now.ProblemCount != 1 {
		t.Errorf("the job forgot what is missing: %+v", now)
	}
	b.wantInside("Pictures/Trip.zip", "Trip/", "Trip/a.txt")
}
