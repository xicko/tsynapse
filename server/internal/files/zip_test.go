package files

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/files/store"
)

func unzipped(t *testing.T, content []byte) map[string]string {
	t.Helper()
	archive, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, file := range archive.File {
		if file.Method != zip.Store {
			t.Errorf("%s is compressed", file.Name)
		}
		reader, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		inside, err := io.ReadAll(reader)
		if err != nil {
			t.Fatalf("read %s: %v", file.Name, err)
		}
		files[file.Name] = string(inside)
	}
	return files
}

func TestAGroupComesAsAZipWithItsFolders(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	in := func(folder string) map[string]any { return membership("trip-0001", "Reise: Köln", 9, folder) }
	h.storeIn(in(""), "map.txt", []byte("one"))
	h.storeIn(in(""), "Map.txt", []byte("two"))
	h.storeIn(in(""), "map.txt", []byte("three"))
	h.storeIn(in(""), "day 1", []byte("a file with the name of a folder"))
	h.storeIn(in("day 1/con"), "../aux.txt", []byte("four"))
	h.storeIn(in("day 1"), "empty", nil)
	last := h.storeIn(in(`C:\Windows`), "nul", []byte("five"))

	got := h.get("/file-groups/" + *last.GroupID + "/content")
	h.want(got, http.StatusOK)
	if length := got.header.Get("Content-Length"); length != fmt.Sprint(len(got.body)) {
		t.Fatalf("Content-Length = %s for %d bytes", length, len(got.body))
	}
	if disposition := got.header.Get("Content-Disposition"); disposition != `attachment; filename="Reise_ K_ln.zip"; filename*=UTF-8''Reise_%20K%C3%B6ln.zip` {
		t.Fatalf("Content-Disposition = %s", disposition)
	}
	files := unzipped(t, got.body)
	want := map[string]string{
		"day 1 (2)":           "a file with the name of a folder",
		"day 1/empty":         "",
		"day 1/_con/_aux.txt": "four",
		"C__Windows/_nul":     "five",
	}
	for name, content := range want {
		if found, exists := files[name]; !exists || found != content {
			t.Errorf("%s = %q, %v", name, found, exists)
		}
		delete(files, name)
	}
	if contents := slices.Sorted(mapValues(files)); len(files) != 3 || !slices.Equal(contents, []string{"one", "three", "two"}) {
		t.Errorf("the files with the same name are %q", files)
	}
	h.want(h.get("/file-groups/"+newID(t)+"/content"), http.StatusNotFound)
}

func mapValues(files map[string]string) func(func(string) bool) {
	return func(yield func(string) bool) {
		for _, content := range files {
			if !yield(content) {
				return
			}
		}
	}
}

func (h *harness) grow(file File, size int64) {
	h.t.Helper()
	if err := os.Truncate(h.path(file.ID), size); err != nil {
		h.t.Fatal(err)
	}
	h.execute("UPDATE files SET size_bytes = $1, received_bytes = $1 WHERE id = $2", size, file.ID)
}

type sparseFile struct {
	*os.File
	nothing []byte
}

func (s sparseFile) Write(piece []byte) (int, error) {
	if len(piece) <= len(s.nothing) && bytes.Equal(piece, s.nothing[:len(piece)]) {
		_, err := s.Seek(int64(len(piece)), io.SeekCurrent)
		return len(piece), err
	}
	return s.File.Write(piece)
}

func (h *harness) downloadSparse(path string) (*os.File, error) {
	h.t.Helper()
	request, err := http.NewRequestWithContext(h.t.Context(), http.MethodGet, h.url+path, nil)
	if err != nil {
		h.t.Fatal(err)
	}
	response, err := h.client.Do(request)
	if err != nil {
		h.t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		h.t.Fatalf("status = %d", response.StatusCode)
	}
	target, err := os.Create(filepath.Join(h.t.TempDir(), "group.zip"))
	if err != nil {
		h.t.Fatal(err)
	}
	h.t.Cleanup(func() { target.Close() })
	copied, err := io.CopyBuffer(struct{ io.Writer }{sparseFile{File: target, nothing: make([]byte, copyPiece)}}, response.Body, make([]byte, copyPiece))
	if err == nil && copied != response.ContentLength {
		h.t.Fatalf("%d bytes came, %d were announced", copied, response.ContentLength)
	}
	return target, err
}

func TestFiveHundredFilesAreOneEntry(t *testing.T) {
	t.Parallel()
	const count, together = 500, 8
	h := newHarness(t)
	in := membership("trip-0001", "Trip", count, "photos")
	first := h.storeIn(in, "0", []byte("0"))
	var senders sync.WaitGroup
	numbers := make(chan int, count)
	for number := 1; number < count; number++ {
		numbers <- number
	}
	close(numbers)
	for range together {
		senders.Go(func() {
			for number := range numbers {
				h.storeIn(in, fmt.Sprint(number), nil)
			}
		})
	}
	senders.Wait()

	h.wantEntries("", "Trip/")
	if found := h.group(*first.GroupID); found.Arrived != count || found.Count != count {
		t.Fatalf("the group is %+v", found)
	}
	got := h.get("/file-groups/" + *first.GroupID + "/content")
	h.want(got, http.StatusOK)
	if files := unzipped(t, got.body); len(files) != count {
		t.Fatalf("the zip has %d files", len(files))
	}
	h.want(h.removeTogether(map[string]any{"groupIds": []string{*first.GroupID}}), http.StatusNoContent)
	h.wantEntries("")
	h.wantOnDisk(first.ID, false)
}

func TestAZipBeyondFourGigabytesStaysOutOfMemory(t *testing.T) {
	const size, limit = 4<<30 + 12345, 24 << 20
	h := newHarness(t)
	in := membership("trip-0001", "Trip", 3, "x")
	large := h.storeIn(in, "a large one", []byte("begin"))
	h.grow(large, size)
	h.storeIn(in, "behind it", []byte("the end"))

	before := allocated()
	target, err := h.downloadSparse("/file-groups/" + *large.GroupID + "/content")
	if err != nil {
		t.Fatal(err)
	}
	if used := allocated() - before; used > limit {
		t.Fatalf("the zip allocated %d MiB, want at most %d", used>>20, limit>>20)
	}
	details, err := target.Stat()
	if err != nil {
		t.Fatal(err)
	}
	archive, err := zip.NewReader(target, details.Size())
	if err != nil {
		t.Fatal(err)
	}
	if len(archive.File) != 2 || archive.File[0].UncompressedSize64 != size || archive.File[1].Name != "x/behind it" {
		t.Fatalf("the zip has %+v", archive.File)
	}
	reader, err := archive.File[1].Open()
	if err != nil {
		t.Fatal(err)
	}
	if content, err := io.ReadAll(reader); err != nil || string(content) != "the end" {
		t.Fatalf("the file behind 4 GiB is %q: %v", content, err)
	}
}

func TestAZipNeverLooksCompleteWithoutAFile(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	const size = 64 << 20
	in := membership("trip-0001", "Trip", 3, "")
	first := h.storeIn(in, "a", []byte("a"))
	h.grow(first, size)
	second := h.storeIn(in, "b", []byte("b"))
	path := "/file-groups/" + *first.GroupID + "/content"

	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, h.url+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := h.client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if _, err := io.CopyN(io.Discard, response.Body, 1<<20); err != nil {
		t.Fatal(err)
	}
	h.want(h.remove("/file-groups/"+*first.GroupID), http.StatusNoContent)
	rest, err := io.Copy(io.Discard, response.Body)
	if !errors.Is(err, io.ErrUnexpectedEOF) || rest+1<<20 < size {
		t.Fatalf("after %d more bytes the answer ended with %v", rest, err)
	}
	h.wantOnDisk(second.ID, false)
}

func TestTheLengthOfAZipIsKnownBefore(t *testing.T) {
	t.Parallel()
	for name, sizes := range map[string][]int64{
		"nothing":         {},
		"small":           {0, 1, zipPiece, zipPiece + 1},
		"more than 65535": make([]int64, 1<<16),
	} {
		contents := make([]packed, 0, len(sizes))
		for index, size := range sizes {
			contents = append(contents, packed{id: uuid.New(), path: fmt.Sprintf("ordner/ä%d", index), sizeBytes: size, createdAt: time.Now()})
		}
		length, err := zipLength(contents)
		if err != nil {
			t.Fatal(err)
		}
		var written counter
		archive := zip.NewWriter(&written)
		for _, content := range contents {
			writer, err := archive.CreateHeader(&zip.FileHeader{Name: content.path, Method: zip.Store, Modified: content.createdAt})
			if err == nil {
				_, err = writer.Write(make([]byte, content.sizeBytes))
			}
			if err != nil {
				t.Fatal(err)
			}
		}
		if err := archive.Close(); err != nil || length != written.total {
			t.Errorf("%s: the length is %d, want %d: %v", name, length, written.total, err)
		}
	}
}

func TestAPathIsFreeOnEverySystem(t *testing.T) {
	t.Parallel()
	contents := pack([]store.File{
		{Name: "A"}, {Name: "a", Folder: "b"}, {Name: "a"}, {Name: "B"}, {Name: "a (2)"}, {Name: "x", Folder: "B/c"},
	})
	var paths []string
	for _, content := range contents {
		paths = append(paths, content.path)
	}
	if want := []string{"A", "b/a", "a (2)", "B (2)", "a (2) (2)", "B/c/x"}; !slices.Equal(paths, want) {
		t.Fatalf("the paths are %q, want %q", paths, want)
	}
}

func TestFilesWithOneNameArePackedAsFastAsOthers(t *testing.T) {
	const count = 2000
	same, different := make([]store.File, count), make([]store.File, count)
	for index := range count {
		same[index] = store.File{Name: "photo.jpg"}
		different[index] = store.File{Name: fmt.Sprintf("photo %d.jpg", index)}
	}
	usual := testing.AllocsPerRun(1, func() { pack(different) })
	if needed := testing.AllocsPerRun(1, func() { pack(same) }); needed > 4*usual {
		t.Fatalf("%d files with one name took %.0f allocations, and others took %.0f", count, needed, usual)
	}
	paths := map[string]bool{}
	for _, content := range pack(same) {
		paths[content.path] = true
	}
	if len(paths) != count || !paths["photo.jpg"] || !paths["photo (2).jpg"] || !paths["photo (2000).jpg"] {
		t.Fatalf("%d files have %d paths", count, len(paths))
	}
}
