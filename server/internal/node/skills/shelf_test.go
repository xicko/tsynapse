package skills

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func (h *house) shelf() (*Shelf, string) {
	h.t.Helper()
	directory := filepath.Join(h.home, "state")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		h.t.Fatal(err)
	}
	state, err := os.OpenRoot(directory)
	if err != nil {
		h.t.Fatal(err)
	}
	h.t.Cleanup(func() { _ = state.Close() })
	shelf, err := OpenShelf(state, directory)
	if err != nil {
		h.t.Fatal(err)
	}
	return shelf, filepath.Join(directory, shelfFolder)
}

func (h *house) lend(shelf *Shelf, off ...string) Loan {
	h.t.Helper()
	loan, err := shelf.Lend(h.find().Choose(off))
	if err != nil {
		h.t.Fatal(err)
	}
	return loan
}

func (h *house) names(folder string) []string {
	h.t.Helper()
	entries, err := os.ReadDir(folder)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		h.t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func (h *house) giveBack(loan Loan) {
	h.t.Helper()
	if err := loan.Return(); err != nil {
		h.t.Fatal(err)
	}
}

func TestEverySessionKeepsItsOwnFolder(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	h.skill("one")
	h.skill("two")
	h.link(h.skillAt(filepath.Join(h.home, "elsewhere", "far")), filepath.Join(h.places.Own, "near"))
	shelf, folder := h.shelf()
	all, again, fewer := h.lend(shelf), h.lend(shelf), h.lend(shelf, "one")
	if len(all.Folders) != 1 || !slices.Equal(all.Folders, again.Folders) || slices.Equal(all.Folders, fewer.Folders) {
		t.Fatalf("the folders are %q, %q and %q", all.Folders, again.Folders, fewer.Folders)
	}
	if names := h.names(all.Folders[0]); !slices.Equal(names, []string{"near", "one", "two"}) {
		t.Fatalf("the first session has %q", names)
	}
	if names := h.names(fewer.Folders[0]); !slices.Equal(names, []string{"near", "two"}) {
		t.Fatalf("the other session has %q", names)
	}
	if target, err := os.Readlink(filepath.Join(all.Folders[0], "near")); err != nil || target != filepath.Join(h.home, "elsewhere", "far") {
		t.Fatalf("the link leads to %q, %v", target, err)
	}
	h.giveBack(all)
	h.giveBack(all)
	if len(h.names(again.Folders[0])) != 3 {
		t.Fatal("the folder is gone while a session uses it")
	}
	h.giveBack(again)
	h.giveBack(fewer)
	if left := h.names(folder); len(left) != 0 {
		t.Fatalf("%q is left", left)
	}
	if later := h.lend(shelf); !slices.Equal(later.Folders, all.Folders) {
		t.Fatalf("the same choice is now in %q, before in %q", later.Folders, all.Folders)
	}
	if own := h.names(h.places.Own); len(own) != 3 || len(h.names(filepath.Join(h.places.Own, "one"))) != 1 {
		t.Fatalf("the skills of the owner are now %q", own)
	}
}

func TestLeftFoldersAreClearedAndNothingBehindThem(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	skill := h.skill("one")
	h.link(skill, filepath.Join(h.home, "state", shelfFolder, "old", "one"))
	shelf, folder := h.shelf()
	if left := h.names(folder); len(left) != 0 {
		t.Fatalf("%q is left", left)
	}
	if len(h.names(skill)) != 1 {
		t.Fatal("the skill itself was removed")
	}
	if loan := h.lend(shelf, "one"); len(loan.Folders) != 0 || len(h.names(folder)) != 0 {
		t.Fatalf("for no skill the folders are %q", loan.Folders)
	}
}

func TestWithoutLinksNothingIsLeftBehind(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	first, second := h.skill("one"), h.skill("two")
	shelf, folder := h.shelf()
	shelf.link = func(string, string) error { return errors.New("no links here") }
	choices := h.find().Choose(nil)
	if _, err := shelf.Lend(choices); err == nil {
		t.Fatal("a folder without links was lent")
	}
	if left := h.names(folder); len(left) != 0 {
		t.Fatalf("%q is left", left)
	}
	if folders := Folders(choices); !slices.Equal(folders, []string{first, second}) {
		t.Fatalf("the folders of the skills are %q", folders)
	}
}
