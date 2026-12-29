package files

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/filename"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestAReceivedFileNeverReplacesAnother(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	outside := filepath.Join(realDirectory(t), "outside.txt")
	write(t, outside, "outside")
	write(t, filepath.Join(h.directory, "a.txt"), "mine")
	link(t, outside, filepath.Join(h.directory, "a (2).txt"))
	link(t, filepath.Join(h.directory, "nowhere"), filepath.Join(h.directory, "a (3).txt"))
	if err := os.Mkdir(filepath.Join(h.directory, "a (4).txt"), 0o700); err != nil {
		t.Fatal(err)
	}
	content := pattern(100, 1)
	sent := h.introduce(described("a.txt", content))
	sent.wantAppended(sent.append(0, content), 100, "complete")
	h.wantNames("a.txt", "a (2).txt", "a (3).txt", "a (4).txt", "a (5).txt")
	h.wantContent("a (5).txt", content)
	h.wantContent("a.txt", []byte("mine"))
	h.wantContent("a (2).txt", []byte("outside"))
}

func TestAFileFindsAFreeNameAmongManyCopies(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	for number := 1; number <= mostCopies; number++ {
		write(t, filepath.Join(h.directory, filename.Numbered("a.txt", number)), "mine")
	}
	content := pattern(100, 1)
	sent := h.introduce(described("a.txt", content))
	sent.wantAppended(sent.append(0, content), 100, "complete")
	names := slices.DeleteFunc(h.names(), func(name string) bool {
		kept, err := os.ReadFile(filepath.Join(h.directory, name))
		return err == nil && string(kept) == "mine"
	})
	if len(h.names()) != mostCopies+1 || len(names) != 1 || !strings.HasPrefix(names[0], "a (") || filepath.Ext(names[0]) != ".txt" {
		t.Fatalf("among %d files the new one is %q", len(h.names()), names)
	}
	h.wantContent(names[0], content)
}

func TestANameThatTheDiskDoesNotKnowIsReplaced(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(100, 1)
	newerThanTheDisk := "Résumé \U0001faea.mp4"
	sent := h.introduce(described(newerThanTheDisk, content))
	sent.wantAppended(sent.append(0, content), 100, "complete")
	names := h.names()
	if len(names) != 1 || !slices.Contains([]string{"Résumé _.mp4", newerThanTheDisk}, names[0]) {
		t.Fatalf("the folder holds %q", names)
	}
	h.wantContent(names[0], content)
}

func TestAReceivedFileStaysInTheFolder(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	outside := realDirectory(t)
	link(t, outside, filepath.Join(h.directory, "linked"))
	content := pattern(10, 1)
	for number, name := range []string{"../escaped.txt", "linked/escaped.txt", outside + "/escaped.txt", `..\escaped.txt`} {
		wanted := described(name, content)
		wanted.Key = strings.Repeat("k", number+1)
		sent := h.introduce(wanted)
		sent.wantAppended(sent.append(0, content), 10, "complete")
	}
	entries, err := os.ReadDir(outside)
	if err != nil || len(entries) != 0 {
		t.Fatalf("%d files escaped, %v", len(entries), err)
	}
	if _, err := os.Lstat(filepath.Join(filepath.Dir(h.directory), "escaped.txt")); err == nil {
		t.Fatal("a file landed above the folder")
	}
	if got := h.names(); len(got) != 5 {
		t.Fatalf("the folder holds %q", got)
	}
}

func TestADamagedFileIsNotKept(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(100, 1)
	sent := h.introduce(described("a.txt", content))
	sent.wantAppended(sent.append(0, content[:50]), 50, "incomplete")
	sent.want(sent.append(50, pattern(50, 9)), http.StatusUnprocessableEntity)
	if h.isOpen() {
		t.Fatal("the computer still waits for a file that it refused")
	}
	h.wantNames()
	h.wantSettled()

	anew := h.introduce(described("a.txt", content))
	if got := anew.received(); got != 0 {
		t.Fatalf("a damaged file continues at %d", got)
	}
	anew.wantAppended(anew.append(0, content), 100, "complete")
	h.wantContent("a.txt", content)
}

func TestAFileNeedsRoom(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(100, 1)
	h.setFree(reservedBytes + 99)
	if _, err := h.expect(t.Context(), described("a.txt", content)); !nodelink.HasCode(err, nodelink.CodeUnavailable) || !strings.Contains(err.Error(), "no space") {
		t.Fatalf("a file without room got %v", err)
	}
	h.setFree(plentyOfRoom)
	tooLarge := described("a.txt", content)
	tooLarge.SizeBytes = largestFile + 1
	if _, err := h.expect(t.Context(), tooLarge); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Fatalf("a file over the limit got %v", err)
	}

	h.setFree(reservedBytes + 150)
	first := h.introduce(described("a.txt", content))
	wanted := described("b.txt", content)
	wanted.Key = "request-2"
	second := h.introduce(wanted)
	first.wantAppended(first.append(0, content[:10]), 10, "incomplete")
	second.want(second.append(0, content), http.StatusInsufficientStorage)
	second.want(second.ask(http.MethodGet), http.StatusNotFound)
	first.wantAppended(first.append(10, content[10:]), 100, "complete")
	h.wantNames("a.txt")
	h.wantSettled()
}

func TestAFolderThatDisappearedRefuses(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(100, 1)
	sent := h.introduce(described("a.txt", content))
	if err := os.Remove(h.directory); err != nil {
		t.Fatal(err)
	}
	got := sent.append(0, content)
	sent.want(got, http.StatusInternalServerError)
	if strings.Contains(got.body, h.directory) {
		t.Fatalf("the answer tells the sender where the folder is: %s", got.body)
	}
	if _, err := os.Lstat(h.directory); err == nil {
		t.Fatal("the folder was made again, perhaps on the wrong disk")
	}
	h.folder.mutex.Lock()
	defer h.folder.mutex.Unlock()
	if h.folder.promised != 0 {
		t.Fatalf("%d bytes stay promised", h.folder.promised)
	}
}

func TestTheFolderIsChecked(t *testing.T) {
	t.Parallel()
	directory := realDirectory(t)
	file := filepath.Join(directory, "file")
	write(t, file, "content")
	for configured, want := range map[string]string{
		"":                                  "TSYN_RECEIVE_DIR",
		"  ":                                "TSYN_RECEIVE_DIR",
		"relative":                          "not an absolute path",
		filepath.Join(directory, "missing"): "there is no folder",
		file:                                "not a folder",
	} {
		if _, err := openFolder(configured, partSuffix); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("openFolder(%q) = %v, want %q", configured, err, want)
		}
	}
	if _, err := os.Lstat(filepath.Join(directory, "missing")); err == nil {
		t.Fatal("a missing folder was made")
	}
}

func TestLeftoversOfAStoppedNodeAreRemoved(t *testing.T) {
	t.Parallel()
	directory := realDirectory(t)
	kept := []string{"a.part", ".tsynapse-notes", "holiday.jpg", ".hidden"}
	for _, name := range append(kept, partPrefix+"ABC"+partSuffix) {
		write(t, filepath.Join(directory, name), name)
	}
	if err := os.Mkdir(filepath.Join(directory, partPrefix+"folder"+partSuffix), 0o700); err != nil {
		t.Fatal(err)
	}
	startIn(t, directory, realDirectory(t))
	entries, err := os.ReadDir(directory)
	if err != nil || len(entries) != len(kept)+1 {
		t.Fatalf("the folder holds %v, %v", entries, err)
	}
	if _, err := os.Lstat(filepath.Join(directory, partPrefix+"ABC"+partSuffix)); err == nil {
		t.Fatal("an unfinished file of an earlier run is still there")
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func link(t *testing.T, target, path string) {
	t.Helper()
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
}
