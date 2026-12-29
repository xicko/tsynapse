package trash

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, path, content string) string {
	t.Helper()
	if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o700), os.WriteFile(path, []byte(content), 0o600)); err != nil {
		t.Fatal(err)
	}
	return path
}

func read(t *testing.T, path string) string {
	t.Helper()
	content, err := fs.ReadFile(os.DirFS(filepath.Dir(path)), filepath.Base(path))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestWhatIsThrownAwayComesBack(t *testing.T) {
	t.Parallel()
	home, can := t.TempDir(), filepath.Join(t.TempDir(), "Trash")
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.Local)
	first, err := throw(write(t, filepath.Join(home, "one", "50% é\n.txt"), "first"), can, now)
	if err != nil {
		t.Fatal(err)
	}
	if want := "[Trash Info]\nPath=" + home + "/one/50%25%20%C3%A9%0A.txt\nDeletionDate=2026-01-02T03:04:05\n"; read(t, first.Note) != want {
		t.Errorf("the note is %q, want %q", read(t, first.Note), want)
	}
	second, err := throw(write(t, filepath.Join(home, "one", "50% é\n.txt"), "second"), can, now)
	if err != nil || second.Kept == first.Kept || read(t, first.Kept) != "first" || read(t, second.Kept) != "second" {
		t.Fatalf("the second one is %+v, %v", second, err)
	}
	if err := Back(first); err != nil || read(t, first.From) != "first" {
		t.Errorf("it does not come back: %v", err)
	}
	if err := Back(second); !errors.Is(err, fs.ErrExist) || read(t, first.From) != "first" || read(t, second.Kept) != "second" {
		t.Errorf("a taken name gives %v", err)
	}
	if left, err := os.ReadDir(filepath.Join(can, notesFolder)); err != nil || len(left) != 1 {
		t.Errorf("%d notes are left, %v", len(left), err)
	}
}

func TestTheTrashTakesOnlyWhatItCanKeep(t *testing.T) {
	t.Parallel()
	home, can := t.TempDir(), filepath.Join(t.TempDir(), "Trash")
	thrown, err := throw(write(t, filepath.Join(home, strings.Repeat("a", 255)), "long"), can, time.Now())
	if err != nil {
		t.Fatalf("a long name: %v", err)
	}
	for _, path := range []string{thrown.Kept, can} {
		if _, err := throw(path, can, time.Now()); !errors.Is(err, ErrInTrash) {
			t.Errorf("%s gives %v", path, err)
		}
	}
	if _, err := throw(filepath.Dir(can), can, time.Now()); !errors.Is(err, ErrHolds) {
		t.Errorf("the folder around the trash gives %v", err)
	}
	if _, err := throw(filepath.Join(home, "nothing"), can, time.Now()); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("nothing gives %v", err)
	}
	if left, err := os.ReadDir(filepath.Join(can, notesFolder)); err != nil || len(left) != 1 {
		t.Errorf("%d notes are left, %v", len(left), err)
	}
	elsewhere := t.TempDir()
	if err := os.Symlink(elsewhere, filepath.Join(home, "Trash")); err != nil {
		t.Fatal(err)
	}
	if _, err := throw(write(t, filepath.Join(home, "b"), "b"), filepath.Join(home, "Trash"), time.Now()); !errors.Is(err, ErrNone) {
		t.Errorf("a trash that is a link gives %v", err)
	}
}

func TestATrashBehindALinkKnowsWhatItHolds(t *testing.T) {
	t.Parallel()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "home")
	if err := os.Symlink(home, link); err != nil {
		t.Fatal(err)
	}
	can := filepath.Join(link, "share", "Trash")
	thrown, err := throw(write(t, filepath.Join(home, "a.txt"), "a"), can, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := throw(filepath.Join(home, "share", "Trash", filesFolder, "a.txt"), can, time.Now()); !errors.Is(err, ErrInTrash) {
		t.Errorf("a file in the trash gives %v", err)
	}
	if _, err := throw(filepath.Join(home, "share"), can, time.Now()); !errors.Is(err, ErrHolds) {
		t.Errorf("the folder around the trash gives %v", err)
	}
	if err := Back(thrown); err != nil || read(t, filepath.Join(home, "a.txt")) != "a" {
		t.Errorf("it does not come back: %v", err)
	}
}

func TestTheBinOfWindowsGetsItsNote(t *testing.T) {
	t.Parallel()
	bin, path := t.TempDir(), write(t, filepath.Join(t.TempDir(), "a é.txt"), "content")
	thrown, err := throwIntoBin(path, bin, 7, time.Unix(1_700_000_000, 0))
	if err != nil {
		t.Fatal(err)
	}
	kept, note := filepath.Base(thrown.Kept), filepath.Base(thrown.Note)
	if !strings.HasPrefix(kept, "$R") || filepath.Ext(kept) != ".txt" || note != "$I"+kept[2:] || read(t, thrown.Kept) != "content" {
		t.Errorf("it is kept as %+v", thrown)
	}
	letters := []rune(path)
	content := read(t, thrown.Note)
	if len(content) != 28+2*(len(letters)+1) || content[0] != 2 || content[8] != 7 || int(content[24]) != len(letters)+1 {
		t.Errorf("the note is %q", content)
	}
	if err := Back(thrown); err != nil || read(t, path) != "content" {
		t.Errorf("it does not come back: %v", err)
	}
	if _, err := throwIntoBin(path, filepath.Join(bin, "nothing"), 7, time.Now()); !errors.Is(err, ErrNone) {
		t.Errorf("a drive without a bin gives %v", err)
	}
}
