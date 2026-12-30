//go:build unix

package explorer

import (
	"archive/zip"
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/servers/serverstest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

var packedAt = time.Date(2026, 12, 20, 18, 2, 0, 0, time.UTC)

type inZip struct {
	name    string
	mode    fs.FileMode
	content string
	change  func(header *zip.FileHeader)
}

func (b *bench) zipped(path string, entries ...inZip) {
	b.Helper()
	var content bytes.Buffer
	archive := zip.NewWriter(&content)
	for _, one := range entries {
		header := &zip.FileHeader{Name: one.name, Method: zip.Deflate, Modified: packedAt}
		header.SetMode(one.mode | 0o640)
		if one.change != nil {
			one.change(header)
		}
		entry, err := archive.CreateHeader(header)
		if err == nil && one.content != "" {
			_, err = entry.Write([]byte(one.content))
		}
		if err != nil {
			b.Fatal(err)
		}
	}
	err := archive.Close()
	if err == nil {
		err = os.WriteFile(filepath.Join(b.home, path), content.Bytes(), 0o600)
	}
	if err != nil {
		b.Fatal(err)
	}
}

func unzipOf(folder string, paths ...string) nodelink.ExplorerNewJob {
	to := home(folder)
	asked := nodelink.ExplorerNewJob{Key: "unzip " + folder, Kind: jobUnzip, To: &to}
	for _, path := range paths {
		asked.Items = append(asked.Items, home(path))
	}
	return asked
}

func TestAZipComesOutAsItWentIn(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("Trip/a.txt", "Trip/deep/b.txt", "Trip/empty/", "out/Trip/mine.txt")
	if err := errors.Join(os.Chmod(filepath.Join(b.home, "Trip/a.txt"), 0o750), os.Chtimes(filepath.Join(b.home, "Trip/a.txt"), packedAt, packedAt), os.Chtimes(filepath.Join(b.home, "Trip/deep"), packedAt, packedAt)); err != nil {
		t.Fatal(err)
	}
	b.work(zipOf([]nodelink.ExplorerSpot{home("Trip")}, "", "Trip.ZIP"))
	told := b.work(unzipOf("out", "Trip.ZIP"))
	if told.State != jobDone || told.ProblemCount != 0 || told.DoneFiles != 2 || *told.Files != 2 || told.DoneBytes != *told.Bytes || !told.CanUndo {
		t.Errorf("the job ended as %+v", told)
	}
	b.wantTree("what came out", "out", "Trip/", "Trip/mine.txt", "Trip (2)/", "Trip (2)/Trip/", "Trip (2)/Trip/a.txt", "Trip (2)/Trip/deep/", "Trip (2)/Trip/deep/b.txt", "Trip (2)/Trip/empty/")
	for path, mode := range map[string]fs.FileMode{"a.txt": 0o750, "deep": 0} {
		details, err := os.Stat(filepath.Join(b.home, "out/Trip (2)/Trip", path))
		if err != nil || !details.ModTime().Equal(packedAt) || mode != 0 && details.Mode().Perm() != mode {
			t.Errorf("%s came out as %v %v: %v", path, details.Mode(), details.ModTime(), err)
		}
	}
	if b.content("out/Trip (2)/Trip/deep/b.txt") != "Trip/deep/b.txt" {
		t.Error("the content is another one")
	}
	undone, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerUndo, nodelink.ExplorerJobID{ID: told.ID})
	if err != nil || b.ended(undone.ID).State != jobDone {
		t.Errorf("undoing it: %+v, %v", undone, err)
	}
	b.wantTree("what came out", "out", "Trip/", "Trip/mine.txt")
}

func TestNothingLeavesTheFolderOfAZip(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("out/", "precious/keep.txt")
	b.zipped("bad.zip",
		inZip{name: "../up.txt", content: "x"},
		inZip{name: "a/../../up.txt", content: "x"},
		inZip{name: "/root.txt", content: "x"},
		inZip{name: `..\windows.txt`, content: "x", change: func(header *zip.FileHeader) { header.CreatorVersion = 0 }},
		inZip{name: "way", mode: fs.ModeSymlink, content: "../../precious"},
		inZip{name: "way/keep.txt", content: "changed"},
		inZip{name: "node.env", content: "x"},
		inZip{name: ".tsynapse-release/x", content: "x"},
		inZip{name: "pipe", mode: fs.ModeNamedPipe},
		inZip{name: "good.txt", content: "good"},
		inZip{name: "good.txt", content: "other"},
		inZip{name: "good.txt/below", content: "x"},
		inZip{name: "locked.txt", content: "x", change: func(header *zip.FileHeader) { header.Flags |= 1 }},
		inZip{name: `sub\from windows.txt`, content: "x", change: func(header *zip.FileHeader) { header.CreatorVersion = 0 }},
	)
	told := b.work(unzipOf("out", "bad.zip"))
	if told.State != jobDone || told.ProblemCount != 11 || told.DoneFiles != 3 {
		t.Errorf("the job ended as %+v", told)
	}
	b.wantTree("what came out", "out", "bad/", "bad/good.txt", "bad/sub/", "bad/sub/from windows.txt", "bad/way/", "bad/way/keep.txt")
	if b.content("precious/keep.txt") != "precious/keep.txt" || b.content("out/bad/good.txt") != "good" {
		t.Error("a file was changed")
	}
	b.wantIn("", "bad.zip", "out", "precious")
}

func TestADamagedZipLeavesNoHalfFile(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("out/", "text.zip")
	b.zipped("a.zip", inZip{name: "a.txt", content: "plain and quite long", change: func(header *zip.FileHeader) { header.Method = zip.Store }})
	path := filepath.Join(b.home, "a.zip")
	content, err := os.ReadFile(path)
	if err == nil {
		err = os.WriteFile(path, bytes.Replace(content, []byte("plain"), []byte("other"), 1), 0o600)
	}
	if err != nil {
		t.Fatal(err)
	}
	told := b.work(unzipOf("out", "a.zip", "text.zip", "nothing.zip"))
	if told.State != jobFailed || told.ProblemCount != 3 || told.DoneBytes != 0 {
		t.Errorf("the job ended as %+v", told)
	}
	b.wantTree("what came out", "out")
}

func TestAZipThatIsTooLargeDoesNotBegin(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("out/")
	var content bytes.Buffer
	archive := zip.NewWriter(&content)
	entry, err := archive.CreateRaw(&zip.FileHeader{Name: "bomb", Method: zip.Deflate, UncompressedSize64: 1 << 60, CompressedSize64: 1})
	if err == nil {
		_, err = entry.Write([]byte{0})
	}
	if err = errors.Join(err, archive.Close(), os.WriteFile(filepath.Join(b.home, "bomb.zip"), content.Bytes(), 0o600)); err != nil {
		t.Fatal(err)
	}
	if told := b.work(unzipOf("out", "bomb.zip")); told.State != jobFailed || told.Problems[0].Code != nodelink.CodeExplorerFull {
		t.Errorf("the job ended as %+v", told)
	}
	b.wantTree("what came out", "out")
}

func TestUnpackingGoesOnAfterARestart(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	end := b.works()
	b.write("out/")
	large := string(bytes.Repeat([]byte("a line that repeats\n"), 4_000_000))
	b.zipped("a.zip", inZip{name: "deep/first.txt", content: "first"}, inZip{name: "deep/large.txt", content: large}, inZip{name: "last.txt", content: "last"})
	started, err := ask[nodelink.ExplorerJob](b, nodelink.MethodExplorerStart, unzipOf("out", "a.zip"))
	if err != nil {
		t.Fatal(err)
	}
	until.True(t, "the large file to begin", func() bool { return b.jobNow(started.ID).DoneFiles == 1 })
	end()
	b.works()
	if told := b.ended(started.ID); told.State != jobDone || told.DoneFiles != 3 || told.DoneBytes != *told.Bytes {
		t.Errorf("the job ended as %+v", told)
	}
	b.wantTree("what came out", "out", "a/", "a/deep/", "a/deep/first.txt", "a/deep/large.txt", "a/last.txt")
}

func TestAnArchiveOfAServerIsUnpackedThereAndHere(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("far/", "here/")
	b.zipped("far/a.zip", inZip{name: "deep/a.txt", content: "from far"})
	place := b.keep(b.attic(serverstest.ServeSFTP(t, filepath.Join(b.home, "far"))))
	here, there := unzipOf("here", "a.zip"), unzipOf("", "a.zip")
	here.Items[0].PlaceID, there.Items[0].PlaceID, there.To.PlaceID = place.ID, place.ID, place.ID
	for folder, asked := range map[string]nodelink.ExplorerNewJob{"here": here, "far": there} {
		told := b.work(asked)
		if told.State != jobDone || told.ProblemCount != 0 || told.DoneFiles != 1 || told.CanUndo != (folder == "here") {
			t.Errorf("the job for %s ended as %+v", folder, told)
		}
		if got := b.content(folder + "/a/deep/a.txt"); got != "from far" {
			t.Errorf("%s has %q", folder, got)
		}
	}
}
