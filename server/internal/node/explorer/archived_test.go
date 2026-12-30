//go:build unix

package explorer

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"image"
	"image/png"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/servers/serverstest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) gzipped(path string, names ...string) {
	b.Helper()
	var content bytes.Buffer
	packed := gzip.NewWriter(&content)
	archive := tar.NewWriter(packed)
	for _, name := range names {
		text := "content of " + name
		err := archive.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(len(text)), ModTime: packedAt})
		if err == nil {
			_, err = io.WriteString(archive, text)
		}
		if err != nil {
			b.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		b.Fatal(err)
	}
	if err := packed.Close(); err != nil {
		b.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(b.home, path), content.Bytes(), 0o600); err != nil {
		b.Fatal(err)
	}
}

func at(placeID, path string) nodelink.ExplorerSpot {
	return nodelink.ExplorerSpot{PlaceID: placeID, Path: path}
}

func (b *bench) wantRead(spot nodelink.ExplorerSpot, arrived <-chan sent, offset int64, want string) {
	b.Helper()
	opened, err := ask[nodelink.ExplorerOpened](b, nodelink.MethodExplorerOpen, spot)
	if err != nil {
		b.Fatal(err)
	}
	if _, err := ask[struct{}](b, nodelink.MethodExplorerRead, nodelink.ExplorerRead{ExplorerSpot: spot, Version: opened.Version, Offset: offset, Length: opened.SizeBytes - offset, Ticket: "abc"}); err != nil {
		b.Fatal(err)
	}
	if got := <-arrived; got.content != want {
		b.Errorf("%s gives %q, want %q", spot.Path, got.content, want)
	}
}

func TestAnArchiveOpensLikeAFolder(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	arrived := b.sends()
	b.write("x.zip/a folder.txt", "Documents/")
	b.zipped("Documents/Trip.zip", inZip{name: "2.txt", content: "two"}, inZip{name: "10.txt", content: "ten"}, inZip{name: "deep/a.txt", content: "from deep"}, inZip{name: ".ssh/id_rsa", content: "key"}, inZip{name: "inner.zip", content: "PK"})
	b.gzipped("Documents/old.tgz", "b/1.txt", "b/2.txt")
	b.link("Documents/Trip.zip", "short.zip")

	documents, err := b.list(in("Documents"))
	if err != nil || !documents.Items[0].IsArchive || !documents.Items[1].IsArchive || documents.Archive != "" {
		t.Fatalf("the folder shows %+v, %v", documents, err)
	}
	folder, err := b.list(in("Documents/Trip.zip"))
	if err != nil {
		t.Fatal(err)
	}
	if got := namesOf(folder); !slices.Equal(got, []string{"deep", "2.txt", "10.txt", "inner.zip"}) || folder.CanWrite || folder.Archive != "Documents/Trip.zip" || folder.Items[3].IsArchive {
		t.Errorf("the archive shows %+v", folder)
	}
	if one := folder.Items[1]; *one.SizeBytes != 3 || !one.ChangedAt.Equal(packedAt) || one.IsReadOnly {
		t.Errorf("a file in it is %+v", one)
	}
	if deep, err := b.list(in("short.zip/deep")); err != nil || !slices.Equal(namesOf(deep), []string{"a.txt"}) || deep.Archive != "short.zip" {
		t.Errorf("a folder in it shows %+v, %v", deep, err)
	}
	if usual, err := b.list(in("x.zip")); err != nil || !slices.Equal(namesOf(usual), []string{"a folder.txt"}) || usual.Archive != "" {
		t.Errorf("a folder with such a name shows %+v, %v", usual, err)
	}

	b.wantRead(home("Documents/Trip.zip/deep/a.txt"), arrived, 0, "from deep")
	b.wantRead(home("Documents/Trip.zip/deep/a.txt"), arrived, 5, "deep")
	b.wantRead(home("Documents/old.tgz/b/2.txt"), arrived, 0, "content of b/2.txt")
	b.wantRead(home("x.zip/a folder.txt"), arrived, 0, "x.zip/a folder.txt")
	details, err := ask[nodelink.ExplorerDetails](b, nodelink.MethodExplorerLook, home("Documents/Trip.zip/.ssh/id_rsa"))
	if err != nil || !details.IsPrivate || details.Folder != "" || details.Name != "id_rsa" {
		t.Errorf("a key in it is %+v, %v", details, err)
	}

	for path, code := range map[string]nodelink.Code{"Documents/Trip.zip/gone": nodelink.CodeExplorerMissing, "Documents/Trip.zip/2.txt": nodelink.CodeExplorerUnsupported, "Documents/Trip.zip/../../x": nodelink.CodeExplorerBadName, "Documents/none.zip": nodelink.CodeExplorerMissing} {
		_, err := b.list(in(path))
		b.wantRefused(path, err, code)
	}
	for _, path := range []string{"Documents/Trip.zip/deep", "Documents/Trip.zip/gone"} {
		if _, err := ask[nodelink.ExplorerOpened](b, nodelink.MethodExplorerOpen, home(path)); err == nil {
			t.Errorf("%s opens as a file", path)
		}
	}
	_, err = ask[nodelink.ExplorerEntry](b, nodelink.MethodExplorerMakeFolder, nodelink.ExplorerNamed{ExplorerSpot: home("Documents/Trip.zip"), Name: "new"})
	b.wantRefused("a new folder in an archive", err, nodelink.CodeExplorerUnsupported)
}

func TestAChangedArchiveIsReadAgain(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.zipped("a.zip", inZip{name: "old.txt", content: "old"})
	if _, err := b.list(in("a.zip")); err != nil {
		t.Fatal(err)
	}
	opened, err := ask[nodelink.ExplorerOpened](b, nodelink.MethodExplorerOpen, home("a.zip/old.txt"))
	if err != nil {
		t.Fatal(err)
	}
	b.zipped("a.zip", inZip{name: "old.txt", content: "new and longer"}, inZip{name: "new.txt", content: "new"})
	if folder, err := b.list(in("a.zip")); err != nil || !slices.Equal(namesOf(folder), []string{"new.txt", "old.txt"}) {
		t.Errorf("it shows %+v, %v", folder, err)
	}
	_, err = ask[struct{}](b, nodelink.MethodExplorerRead, nodelink.ExplorerRead{ExplorerSpot: home("a.zip/old.txt"), Version: opened.Version, Length: 3, Ticket: "abc"})
	b.wantRefused("a part of the old file", err, nodelink.CodeExplorerStale)
}

func TestAnArchiveSaysHowManyEntriesAreNotShown(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	good := inZip{name: "deep/a.txt", content: "a"}
	b.zipped("whole.zip", good)
	b.zipped("out.zip", good, inZip{name: "../b.txt", content: "b"}, inZip{name: "/c.txt", content: "c"})
	b.zipped("twice.zip", good, good)
	b.zipped("long.zip", good, inZip{name: strings.Repeat("a", 5_000), content: "b"})
	b.zipped("both.zip", good, good, inZip{name: "../b.txt", content: "b"})
	for path, want := range map[string]nodelink.ExplorerNotShown{"whole.zip": {}, "out.zip": {Count: 2, Why: "leads_out"}, "twice.zip": {Count: 1, Why: "twice"}, "long.zip": {Count: 1, Why: "too_long"}, "both.zip": {Count: 2, Why: "several"}} {
		folder, err := b.list(in(path))
		if err != nil {
			t.Fatal(err)
		}
		if got := folder.NotShown; got == nil && want.Count > 0 || got != nil && *got != want {
			t.Errorf("%s says %+v", path, got)
		}
		if deep, err := b.list(in(path + "/deep")); err != nil || deep.NotShown != nil {
			t.Errorf("a folder of %s says %+v, %v", path, deep.NotShown, err)
		}
	}
	b.zipped("evil.zip", inZip{name: "../b.txt", content: "b"})
	_, err := b.list(in("evil.zip"))
	b.wantRefused("an archive without a good name", err, nodelink.CodeExplorerDamaged)
}

func TestAnArchiveSaysWhyItStaysClosed(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("text.zip", "text.tgz", ".config/tsynapse/own.zip")
	b.zipped("locked.zip", inZip{name: "a.txt", content: "x", change: func(header *zip.FileHeader) { header.Flags |= 1 }})
	for path, code := range map[string]nodelink.Code{"text.zip": nodelink.CodeExplorerDamaged, "text.tgz": nodelink.CodeExplorerDamaged, "locked.zip": nodelink.CodeExplorerLocked, ".config/tsynapse/own.zip": nodelink.CodeExplorerDenied} {
		_, err := b.list(in(path))
		b.wantRefused(path, err, code)
	}
}

func TestAPictureInAZipHasASmallOne(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	var drawn bytes.Buffer
	if err := png.Encode(&drawn, image.NewGray(image.Rect(0, 0, 40, 30))); err != nil {
		t.Fatal(err)
	}
	b.zipped("a.zip", inZip{name: "boat.png", content: drawn.String()}, inZip{name: "text.png", content: "text"})
	folder, err := b.list(in("a.zip"))
	if err != nil || !folder.Items[0].HasThumbnail {
		t.Fatalf("it shows %+v, %v", folder, err)
	}
	if small, err := ask[nodelink.ExplorerThumbnail](b, nodelink.MethodExplorerThumbnail, home("a.zip/boat.png")); err != nil || len(small.JPEG) == 0 {
		t.Errorf("the small picture has %d bytes, %v", len(small.JPEG), err)
	}
	_, err = ask[nodelink.ExplorerThumbnail](b, nodelink.MethodExplorerThumbnail, home("a.zip/text.png"))
	b.wantRefused("no picture", err, nodelink.CodeExplorerMissing)
}

func TestChosenFilesComeOutOfAnArchive(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.works()
	b.write("out/deep/mine.txt", "far/", "Trip.zip.txt")
	b.zipped("Trip.zip", inZip{name: "deep/a.txt", content: "a"}, inZip{name: "deep/way", mode: fs.ModeSymlink, content: "../../precious"}, inZip{name: "b.txt", content: "b"}, inZip{name: "c.txt", content: "c"})
	b.gzipped("old.tar.gz", "x/1.txt", "x/2.txt", "y.txt")

	told := b.ended(b.carry(jobCopy, "out", thereBoth, "Trip.zip/deep", "Trip.zip/b.txt").ID)
	if told.State != jobDone || told.DoneFiles != 2 || told.ProblemCount != 1 || told.Problems[0].Path != "Trip.zip/deep/way" || !told.CanUndo {
		t.Errorf("the copy ended as %+v", told)
	}
	b.wantTree("what came out", "out", "b.txt", "deep/", "deep/mine.txt", "deep (2)/", "deep (2)/a.txt")

	folder, err := b.list(in("old.tar.gz"))
	if err != nil {
		t.Fatal(err)
	}
	place := b.keep(b.attic(serverstest.ServeSFTP(t, filepath.Join(b.home, "far"))))
	to := at(place.ID, "")
	whole := nodelink.ExplorerNewJob{Key: "whole", Kind: jobCopy, To: &to, AllIn: &nodelink.ExplorerWholeFolder{ExplorerSpot: home("old.tar.gz"), Mark: folder.Mark}}
	if told := b.work(whole); told.State != jobDone || told.DoneFiles != 3 || told.ProblemCount != 0 {
		t.Errorf("the copy to a server ended as %+v", told)
	}
	b.wantTree("what came to the server", "far", "x/", "x/1.txt", "x/2.txt", "y.txt")
	if got := b.content("far/x/2.txt"); got != "content of x/2.txt" {
		t.Errorf("it holds %q", got)
	}

	for _, kind := range []string{jobMove, jobDelete} {
		var into *nodelink.ExplorerSpot
		if kind == jobMove {
			into = &nodelink.ExplorerSpot{PlaceID: "home", Path: "out"}
		}
		if told := b.work(nodelink.ExplorerNewJob{Key: kind, Kind: kind, To: into, Items: []nodelink.ExplorerSpot{home("Trip.zip/c.txt")}}); told.State != jobFailed {
			t.Errorf("%s ended as %+v", kind, told)
		}
	}
	if folder, err := b.list(in("Trip.zip")); err != nil || folder.Total != 3 {
		t.Errorf("afterwards the archive shows %+v, %v", folder, err)
	}
}

func TestAnArchiveOnEachServerOpens(t *testing.T) {
	t.Parallel()
	for kind, serve := range everyServer() {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.works()
			arrived := b.sends()
			b.write("far/", "out/")
			b.zipped("far/a.zip", inZip{name: "deep/a.txt", content: strings.Repeat("from far ", 100)}, inZip{name: "deep/boat.png", content: "x"})
			b.gzipped("far/old.tgz", "b/1.txt", "b/2.txt")
			place := b.keep(serve(b, filepath.Join(b.home, "far")))
			folder, err := b.listAt(place.ID, "")
			if err != nil || folder.Total != 2 || !folder.Items[0].IsArchive || !folder.Items[1].IsArchive {
				t.Fatalf("the server shows %+v, %v", folder, err)
			}
			deep, err := b.listAt(place.ID, "a.zip/deep")
			if err != nil || !slices.Equal(namesOf(deep), []string{"a.txt", "boat.png"}) || deep.Archive != "a.zip" || deep.Items[1].HasThumbnail {
				t.Errorf("the archive shows %+v, %v", deep, err)
			}
			b.wantRead(at(place.ID, "a.zip/deep/a.txt"), arrived, 891, "from far ")
			b.wantRead(at(place.ID, "old.tgz/b/2.txt"), arrived, 0, "content of b/2.txt")
			to := home("out")
			if told := b.work(nodelink.ExplorerNewJob{Key: "out", Kind: jobCopy, To: &to, Items: []nodelink.ExplorerSpot{at(place.ID, "a.zip/deep/a.txt"), at(place.ID, "old.tgz/b")}}); told.State != jobDone || told.DoneFiles != 3 {
				t.Errorf("the copy ended as %+v", told)
			}
			b.wantTree("what came out", "out", "a.txt", "b/", "b/1.txt", "b/2.txt")
		})
	}
}
