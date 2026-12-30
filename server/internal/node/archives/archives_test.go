package archives_test

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/archives"
)

type shelf struct {
	content io.ReaderAt
	size    int64
	read    atomic.Int64
	parts   atomic.Int64
}

func (s *shelf) Size() int64  { return s.size }
func (s *shelf) Close() error { return nil }

func (s *shelf) Part(offset, length int64) (io.ReadCloser, error) {
	s.parts.Add(1)
	return io.NopCloser(io.TeeReader(io.NewSectionReader(s.content, offset, length), counted{&s.read})), nil
}

func (s *shelf) open(context.Context) (archives.File, error) { return s, nil }

type counted struct{ count *atomic.Int64 }

func (c counted) Write(content []byte) (int, error) {
	c.count.Add(int64(len(content)))
	return len(content), nil
}

func holding(content []byte) *shelf {
	return &shelf{content: bytes.NewReader(content), size: int64(len(content))}
}

type one struct {
	name    string
	content string
	mode    fs.FileMode
	change  func(header *zip.FileHeader)
}

func zipped(t *testing.T, entries ...one) *shelf {
	t.Helper()
	var content bytes.Buffer
	archive := zip.NewWriter(&content)
	for _, entry := range entries {
		header := &zip.FileHeader{Name: entry.name, Method: zip.Deflate}
		header.SetMode(entry.mode | 0o640)
		if entry.change != nil {
			entry.change(header)
		}
		into, err := archive.CreateHeader(header)
		if err == nil && entry.content != "" {
			_, err = io.WriteString(into, entry.content)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return holding(content.Bytes())
}

func tarred(t *testing.T, isGzipped bool, entries ...tar.Header) *shelf {
	t.Helper()
	var content bytes.Buffer
	var into io.Writer = &content
	packed := gzip.NewWriter(&content)
	if isGzipped {
		into = packed
	}
	archive := tar.NewWriter(into)
	for _, header := range entries {
		text := "content of " + header.Name
		if header.Typeflag == 0 && !strings.HasSuffix(header.Name, "/") {
			header.Size = int64(len(text))
		}
		header.Mode = 0o600
		err := archive.WriteHeader(&header)
		if err == nil && header.Size > 0 {
			_, err = io.WriteString(archive, text)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if isGzipped {
		if err := packed.Close(); err != nil {
			t.Fatal(err)
		}
	}
	return holding(content.Bytes())
}

func tree(folder *archives.Entry, above string) []string {
	var all []string
	for _, entry := range folder.Children() {
		if entry.IsDir() {
			all = append(all, above+entry.Name()+"/")
			all = append(all, tree(entry, above+entry.Name()+"/")...)
			continue
		}
		all = append(all, above+entry.Name())
	}
	slices.Sort(all)
	return all
}

func read(t *testing.T, kind archives.Kind, from *shelf) *archives.Archive {
	t.Helper()
	found, err := archives.Read(t.Context(), kind, from.open)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func wantTree(t *testing.T, found *archives.Archive, want ...string) {
	t.Helper()
	root, _ := found.Find("")
	if got := tree(root, ""); !slices.Equal(got, want) {
		t.Errorf("the archive shows %q, want %q", got, want)
	}
}

func contentOf(t *testing.T, found *archives.Archive, from *shelf, path string, offset, length int64) (string, error) {
	t.Helper()
	entry, isThere := found.Find(path)
	if !isThere {
		t.Fatalf("%s is not there", path)
	}
	if length < 0 {
		length = entry.Size() - offset
	}
	opened, err := found.Open(t.Context(), from.open, entry, offset, length)
	if err != nil {
		return "", err
	}
	defer func() { _ = opened.Close() }()
	content, err := io.ReadAll(opened)
	return string(content), err
}

func TestTheEndingSaysWhatOpens(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]archives.Kind{"a.zip": archives.Zip, "A.ZIP": archives.Zip, "a.tar": archives.Tar, "a.tar.gz": archives.GzippedTar, "a.TGZ": archives.GzippedTar, ".zip": archives.None, "a.gz": archives.None, "zip": archives.None} {
		if got := archives.KindOf(name); got != want {
			t.Errorf("%s is %v, want %v", name, got, want)
		}
	}
	if got := archives.WithoutEnding("trip.2026.tar.gz"); got != "trip.2026" {
		t.Errorf("without its ending it is %q", got)
	}
}

func TestNoNameLeadsOutOfAnArchive(t *testing.T) {
	t.Parallel()
	fromWindows := func(header *zip.FileHeader) { header.CreatorVersion = 0 }
	found := read(t, archives.Zip, zipped(t,
		one{name: "../up.txt"}, one{name: "a/../../up.txt"}, one{name: "/etc/passwd"}, one{name: "//server/share.txt"},
		one{name: "C:/Windows/a.dll"}, one{name: `..\up.txt`, change: fromWindows}, one{name: `C:\a.txt`, change: fromWindows}, one{name: "nul\x00.txt"},
		one{name: "a//b.txt"}, one{name: strings.Repeat("d/", 201) + "deep.txt"}, one{name: strings.Repeat("n", 5000)},
		one{name: "./good.txt", content: "good"}, one{name: "Good.txt", content: "Good"}, one{name: "good.txt", content: "other"},
		one{name: `sub\inside.txt`, change: fromWindows},
	))
	wantTree(t, found, "Good.txt", "good.txt", "sub/", "sub/inside.txt")
	if got := len(found.LeftOut()); got != 12 {
		t.Errorf("%d names are left out, want 12", got)
	}
}

func TestALinkIsNoWayToAnywhere(t *testing.T) {
	t.Parallel()
	found := read(t, archives.Zip, zipped(t, one{name: "way", mode: fs.ModeSymlink, content: "../../precious"}, one{name: "way/keep.txt", content: "x"}, one{name: "out", mode: fs.ModeSymlink, content: "/etc"}))
	wantTree(t, found, "out", "way/", "way/keep.txt")
	if got := found.LeftOut(); len(got) != 1 || !errors.Is(got[0].Why, archives.ErrLink) {
		t.Errorf("left out is %v", got)
	}
	if _, err := contentOf(t, found, holding(nil), "out", 0, 1); !errors.Is(err, archives.ErrNoFile) {
		t.Errorf("a link opens with %v", err)
	}

	from := tarred(t, false, tar.Header{Name: "a.txt"}, tar.Header{Name: "same.txt", Typeflag: tar.TypeLink, Linkname: "./a.txt"}, tar.Header{Name: "shadow", Typeflag: tar.TypeLink, Linkname: "../../etc/shadow"})
	packed := read(t, archives.Tar, from)
	if got, err := contentOf(t, packed, from, "same.txt", 0, -1); err != nil || got != "content of a.txt" {
		t.Errorf("the second name of a file gives %q, %v", got, err)
	}
	if shadow, _ := packed.Find("shadow"); shadow.Mode().Type() != fs.ModeSymlink {
		t.Errorf("a name for a file outside is %v", shadow.Mode())
	}
}

func TestAnArchiveOnlyWithBadNamesSaysSo(t *testing.T) {
	t.Parallel()
	if _, err := archives.Read(t.Context(), archives.Zip, zipped(t, one{name: "../a"}, one{name: "/b"}).open); !errors.Is(err, archives.ErrLeadsOut) {
		t.Errorf("it says %v", err)
	}
	wantTree(t, read(t, archives.Zip, zipped(t)))
}

func TestALockedZipSaysSo(t *testing.T) {
	t.Parallel()
	lock := func(header *zip.FileHeader) { header.Flags |= 1 }
	if _, err := archives.Read(t.Context(), archives.Zip, zipped(t, one{name: "a/"}, one{name: "a/b.txt", content: "x", change: lock}).open); !errors.Is(err, archives.ErrLocked) {
		t.Errorf("a locked zip says %v", err)
	}
	from := zipped(t, one{name: "open.txt", content: "open"}, one{name: "locked.txt", content: "x", change: lock})
	found := read(t, archives.Zip, from)
	if _, err := contentOf(t, found, from, "locked.txt", 0, -1); !errors.Is(err, archives.ErrLocked) {
		t.Errorf("a locked file says %v", err)
	}
	if got, err := contentOf(t, found, from, "open.txt", 0, -1); err != nil || got != "open" {
		t.Errorf("the open file gives %q, %v", got, err)
	}
}

func TestADamagedArchiveSaysSo(t *testing.T) {
	t.Parallel()
	whole := map[archives.Kind]*shelf{
		archives.Zip:        zipped(t, one{name: "a.txt", content: strings.Repeat("text", 5000)}),
		archives.Tar:        tarred(t, false, tar.Header{Name: "a.txt"}, tar.Header{Name: "b.txt"}),
		archives.GzippedTar: tarred(t, true, tar.Header{Name: "a.txt"}, tar.Header{Name: "b.txt"}),
	}
	for kind, from := range whole {
		content := make([]byte, from.size)
		if _, err := from.content.ReadAt(content, 0); err != nil && !errors.Is(err, io.EOF) {
			t.Fatal(err)
		}
		for what, broken := range map[string][]byte{"half": content[:2*len(content)/5], "text": []byte(strings.Repeat("this is a text. ", 100)), "empty": {}} {
			_, err := archives.Read(t.Context(), kind, holding(broken).open)
			if kind == archives.Tar && what == "empty" {
				continue
			}
			if !errors.Is(err, archives.ErrDamaged) {
				t.Errorf("%s as %v says %v", what, kind, err)
			}
		}
	}
	store := func(header *zip.FileHeader) { header.Method = zip.Store }
	from := zipped(t, one{name: "a.txt", content: "plain and quite long", change: store})
	content := make([]byte, from.size)
	_, _ = from.content.ReadAt(content, 0)
	changed := holding(bytes.Replace(content, []byte("plain"), []byte("other"), 1))
	if _, err := contentOf(t, read(t, archives.Zip, changed), changed, "a.txt", 0, -1); !errors.Is(err, archives.ErrDamaged) {
		t.Errorf("a changed file says %v", err)
	}
}

func rawZip(t *testing.T, headers ...zip.FileHeader) *shelf {
	t.Helper()
	var content bytes.Buffer
	archive := zip.NewWriter(&content)
	for _, header := range headers {
		if _, err := archive.CreateRaw(&header); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return holding(content.Bytes())
}

func TestASmallArchiveCannotBecomeALargeOne(t *testing.T) {
	t.Parallel()
	bomb := rawZip(t, zip.FileHeader{Name: "bomb", Method: zip.Deflate, UncompressedSize64: 1 << 40, CompressedSize64: 10}, zip.FileHeader{Name: "endless", Method: zip.Deflate, UncompressedSize64: math.MaxUint64, CompressedSize64: 10})
	found := read(t, archives.Zip, bomb)
	if _, err := contentOf(t, found, bomb, "bomb", 0, 100); !errors.Is(err, archives.ErrGrows) {
		t.Errorf("a bomb says %v", err)
	}
	if _, err := contentOf(t, found, bomb, "endless", 0, 100); !errors.Is(err, archives.ErrDamaged) {
		t.Errorf("a file of no possible size says %v", err)
	}
	overlapping := rawZip(t, zip.FileHeader{Name: "a", Method: zip.Deflate, UncompressedSize64: 1 << 20, CompressedSize64: 200}, zip.FileHeader{Name: "b", Method: zip.Deflate, UncompressedSize64: 1 << 20, CompressedSize64: 200})
	if _, err := archives.Read(t.Context(), archives.Zip, overlapping.open); !errors.Is(err, archives.ErrDamaged) {
		t.Errorf("files that share their bytes say %v", err)
	}
	longer := zipped(t, one{name: "a.txt", content: strings.Repeat("a", 100_000)})
	content := make([]byte, longer.size)
	_, _ = longer.content.ReadAt(content, 0)
	lying := holding(bytes.Replace(content, []byte{0xa0, 0x86, 0x01, 0x00, 5, 0, 0, 0}, []byte{10, 0, 0, 0, 5, 0, 0, 0}, 1))
	if got, err := contentOf(t, read(t, archives.Zip, lying), lying, "a.txt", 0, -1); err == nil && len(got) > 100_000 {
		t.Errorf("a file that lies about its size gives %d bytes", len(got))
	}
	if !archives.Grows(1<<40, 1<<20) || archives.Grows(1<<20, 1) || archives.Grows(1<<40, 1<<35) {
		t.Error("what grows too much is judged another way")
	}
}

func TestTheListOfAnArchiveHasALimit(t *testing.T) {
	t.Parallel()
	folders := make([]one, 0, 1100)
	for index := range cap(folders) {
		folders = append(folders, one{name: strings.Repeat(string(rune('a'+index%26))+string(rune('a'+index/26))+"/", 190) + "x"})
	}
	if _, err := archives.Read(t.Context(), archives.Zip, zipped(t, folders...).open); !errors.Is(err, archives.ErrLarge) {
		t.Errorf("too many folders say %v", err)
	}
	long := make([]tar.Header, 0, 40)
	for range cap(long) {
		long = append(long, tar.Header{Name: strings.Repeat("n", 1_000_000)})
	}
	if _, err := archives.Read(t.Context(), archives.GzippedTar, tarred(t, true, long...).open); !errors.Is(err, archives.ErrLarge) {
		t.Errorf("a list of long names says %v", err)
	}
}

func TestAnyPartOfAFileCanBeRead(t *testing.T) {
	t.Parallel()
	changed := time.Date(2026, 12, 20, 18, 2, 0, 0, time.UTC)
	text := strings.Repeat("0123456789", 20_000)
	store := func(header *zip.FileHeader) { header.Method, header.Modified = zip.Store, changed }
	from := zipped(t, one{name: "a/packed.txt", content: text}, one{name: "a/stored.txt", content: text, change: store}, one{name: "a/empty.txt"})
	found := read(t, archives.Zip, from)
	wantTree(t, found, "a/", "a/empty.txt", "a/packed.txt", "a/stored.txt")
	for _, path := range []string{"a/packed.txt", "a/stored.txt"} {
		if got, err := contentOf(t, found, from, path, 0, -1); err != nil || got != text {
			t.Errorf("%s gives %d bytes, %v", path, len(got), err)
		}
		if got, err := contentOf(t, found, from, path, 123_456, 7); err != nil || got != text[123_456:123_463] {
			t.Errorf("a part of %s is %q, %v", path, got, err)
		}
		if _, err := contentOf(t, found, from, path, 199_999, 2); err == nil {
			t.Errorf("%s gives more than it has", path)
		}
	}
	if got, err := contentOf(t, found, from, "a/empty.txt", 0, -1); err != nil || got != "" {
		t.Errorf("an empty file gives %q, %v", got, err)
	}
	stored, _ := found.Find("a/stored.txt")
	if !stored.ModTime().Equal(changed) || stored.Mode() != 0o640 {
		t.Errorf("it is from %v with %v", stored.ModTime(), stored.Mode())
	}

	for _, isGzipped := range []bool{false, true} {
		kind := archives.Tar
		if isGzipped {
			kind = archives.GzippedTar
		}
		from := tarred(t, isGzipped, tar.Header{Name: "./b/"}, tar.Header{Name: "./b/1.txt"}, tar.Header{Name: "./b/2.txt"}, tar.Header{Name: "./3.txt"})
		found := read(t, kind, from)
		wantTree(t, found, "3.txt", "b/", "b/1.txt", "b/2.txt")
		for _, path := range []string{"b/2.txt", "b/1.txt", "3.txt", "b/2.txt"} {
			entry, _ := found.Find(path)
			if start, err := found.Start(t.Context(), from.open, entry, 7); err != nil || string(start) != "content" {
				t.Errorf("%s begins with %q, %v", path, start, err)
			}
			if got, err := contentOf(t, found, from, path, 8, -1); err != nil || got != "of ./"+path {
				t.Errorf("%s gives %q, %v", path, got, err)
			}
		}
	}
}

func TestAPackedTarIsReadOnceForAllItsFiles(t *testing.T) {
	t.Parallel()
	headers := make([]tar.Header, 0, 500)
	for index := range cap(headers) {
		headers = append(headers, tar.Header{Name: "folder/" + strings.Repeat("x", index%50) + string(rune('0'+index/50)) + ".txt"})
	}
	from := tarred(t, true, headers...)
	found := read(t, archives.GzippedTar, from)
	from.read.Store(0)
	folder, _ := found.Find("folder")
	for _, entry := range folder.Children() {
		if _, err := contentOf(t, found, from, "folder/"+entry.Name(), 0, -1); err != nil {
			t.Fatal(err)
		}
	}
	if got := from.read.Load(); got > from.size {
		t.Errorf("%d bytes were read of %d", got, from.size)
	}
}

type holes struct{ *os.File }

func (h holes) Write(content []byte) (int, error) {
	if len(content) > 4096 && len(bytes.Trim(content, "\x00")) == 0 {
		_, err := h.Seek(int64(len(content)), io.SeekCurrent)
		return len(content), err
	}
	return h.File.Write(content)
}

func TestTheListOfALargeZipIsReadWithoutTheRest(t *testing.T) {
	t.Parallel()
	const files, each = 1000, 1 << 20
	file, err := os.Create(filepath.Join(t.TempDir(), "large.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	archive := zip.NewWriter(holes{file})
	nothing := make([]byte, each)
	for index := range files {
		into, err := archive.CreateRaw(&zip.FileHeader{Name: "Pictures/2026/IMG_" + strings.Repeat("0", index%4) + time.Duration(index).String() + ".jpg", Method: zip.Store, UncompressedSize64: each, CompressedSize64: each})
		if err == nil {
			_, err = into.Write(nothing)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	details, err := file.Stat()
	if err != nil {
		t.Fatal(err)
	}
	from := &shelf{content: file, size: details.Size()}
	found := read(t, archives.Zip, from)
	if got := found.Entries(); got != files+2 {
		t.Errorf("it shows %d entries", got)
	}
	t.Logf("a zip of %d bytes with %d files: %d bytes were read in %d parts", from.size, files, from.read.Load(), from.parts.Load())
	if got := from.read.Load(); got > 256<<10 {
		t.Errorf("%d bytes were read for the list", got)
	}
}
