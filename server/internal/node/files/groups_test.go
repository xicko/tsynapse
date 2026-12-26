package files

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (h *fakeHub) storeIn(group nodelink.FileGroup, folder, id, name string, content []byte) {
	h.store(id, name, content)
	h.mutex.Lock()
	defer h.mutex.Unlock()
	last := &h.waiting[len(h.waiting)-1]
	last.Group, last.Folder, last.SenderName = &group, folder, "phone"
}

func (h *harness) tree() []string {
	h.t.Helper()
	found := []string{}
	err := fs.WalkDir(os.DirFS(h.directory), ".", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			found = append(found, path)
		}
		return err
	})
	if err != nil {
		h.t.Fatal(err)
	}
	return found
}

func (h *harness) wantTree(want ...string) {
	h.t.Helper()
	slices.Sort(want)
	if got := h.tree(); !slices.Equal(got, want) {
		h.t.Fatalf("the folder holds %q, want %q", got, want)
	}
}

func groupOf(key, name string, count int32) nodelink.FileGroup {
	return nodelink.FileGroup{Key: key, Name: name, Count: count}
}

func TestAGroupKeepsItsFolders(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		trip, tour := groupOf("trip-0001", "v1.2 trip", 4), groupOf("trip-0002", "v1.2 trip", 1)
		hub.storeIn(trip, "", "f1", "map.txt", pattern(10, 1))
		hub.storeIn(trip, "day 1/morning", "f2", "a.txt", pattern(20, 2))
		hub.storeIn(tour, "", "f3", "map.txt", pattern(30, 3))
		h.deliveriesFrom(hub).collectAll(t.Context(), hub)
		h.stop()

		again := h.startAgain()
		hub.storeIn(trip, "day 1", "f4", "b.txt", pattern(10, 4))
		hub.storeIn(trip, "DAY 1", "f5", "morning", pattern(20, 5))
		again.deliveriesFrom(hub).collectAll(t.Context(), hub)

		tree := again.tree()
		for _, path := range []string{"v1.2 trip/map.txt", "v1.2 trip/day 1/morning/a.txt", "v1.2 trip (2)/map.txt", "v1.2 trip/day 1/b.txt"} {
			if !slices.Contains(tree, path) {
				t.Errorf("%s is not among %q", path, tree)
			}
		}
		if len(tree) != 5 {
			t.Errorf("the folder holds %q", tree)
		}
	})
}

func TestAGroupStaysInTheFolder(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		outside := realDirectory(t)
		link(t, outside, filepath.Join(h.directory, "linked"))
		for index, place := range []struct{ group, folder, name string }{
			{"../..", "../../..", "../a"},
			{"/etc", "/etc//x", "passwd"},
			{`C:\Windows`, `..\con`, "nul"},
			{"linked", "", "b"},
			{"..", ".", "c"},
		} {
			hub.storeIn(groupOf(fmt.Sprintf("group-%04d", index), place.group, 1), place.folder, fmt.Sprint("f", index), place.name, pattern(10+index, 1))
		}
		h.deliveriesFrom(hub).collectAll(t.Context(), hub)
		h.wantTree(
			"_/file/file/file/_a",
			"_etc/file/etc/file/x/passwd",
			"C__Windows/_con/_nul",
			"linked",
			"linked (2)/b",
			"file/file/c",
		)
		if left, err := os.ReadDir(outside); err != nil || len(left) != 0 {
			t.Fatalf("outside are %v: %v", left, err)
		}
	})
}

func TestTwoGroupsWithTheSameNameAtOnce(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	root, err := os.OpenRoot(h.directory)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	directories := make([][]string, 2)
	var working sync.WaitGroup
	for index := range directories {
		directories[index] = make([]string, 20)
		wanted := groupOf(fmt.Sprintf("trip-%04d", index), "Trip", 20)
		for number := range directories[index] {
			working.Go(func() {
				directories[index][number], _ = h.ledger.directoryFor(root, placementOf(sender, &wanted, "x"))
			})
		}
	}
	working.Wait()
	one, other := slices.Compact(directories[0]), slices.Compact(directories[1])
	if len(one) != 1 || len(other) != 1 || one[0] == other[0] {
		t.Fatalf("the groups are in %q and %q", one, other)
	}
}

func TestAMovedGroupFolderIsMadeAgain(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		trip := groupOf("trip-0001", "Trip", 3)
		hub.storeIn(trip, "", "f1", "a", pattern(10, 1))
		collected := h.deliveriesFrom(hub)
		collected.collectAll(t.Context(), hub)
		if err := os.Rename(filepath.Join(h.directory, "Trip"), filepath.Join(h.directory, "Kept")); err != nil {
			t.Fatal(err)
		}
		hub.storeIn(trip, "", "f2", "b", pattern(20, 1))
		collected.collectAll(t.Context(), hub)
		write(t, filepath.Join(h.directory, "Trip", "x"), "a file where a folder should be")
		hub.storeIn(trip, "x", "f3", "c", pattern(30, 1))
		collected.collectAll(t.Context(), hub)
		h.wantTree("Kept/a", "Trip/b", "Trip/x", "Trip/x (2)/c")
	})
}

func TestADirectFileJoinsItsGroup(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	content := pattern(100, 1)
	wanted := described("a.txt", content)
	trip := groupOf("trip-0001", "Trip", 2)
	wanted.Group, wanted.Folder = &trip, "day 1"
	sent := h.introduce(wanted)
	sent.wantAppended(sent.append(0, content), 100, "complete")
	h.wantTree("Trip/day 1/a.txt")

	hub := &fakeHub{}
	hub.storeIn(trip, "day 1", "f1", "b.txt", pattern(10, 1))
	h.deliveriesFrom(hub).collectAll(t.Context(), hub)
	h.wantTree("Trip/day 1/a.txt", "Trip/day 1/b.txt")
}

func TestAGroupIsToldWhenItIsComplete(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		trip := groupOf("trip-0001", "Trip", 40)
		collected := h.deliveriesFrom(hub)
		for number := range 40 {
			hub.storeIn(trip, "", fmt.Sprintf("f%02d", number), fmt.Sprint(number), pattern(10+number, 1))
			collected.collectAll(t.Context(), hub)
			until.StillAfter(missingAfter / 2)
		}
		until.StillAfter(missingAfter)
		want := []message{{Title: "Trip from phone", Body: "40 files. " + h.announcer.place, About: receivedFiles}}
		if got := h.messages(); !slices.Equal(got, want) {
			t.Fatalf("told %+v, want %+v", got, want)
		}
	})
}

func TestAGroupThatMissesAFileIsToldAfterAWhile(t *testing.T) {
	inBubble(t, func(t *testing.T, h *harness, hub *fakeHub) {
		trip := groupOf("trip-0001", "Trip", 3)
		collected := h.deliveriesFrom(hub)
		hub.storeIn(trip, "", "f1", "a", pattern(10, 1))
		hub.storeIn(trip, "", "f2", "b", pattern(20, 1))
		hub.storeIn(trip, "", "f3", "c", pattern(30, 1))
		hub.files["f3"] = pattern(30, 2)
		collected.collectAll(t.Context(), hub)
		until.StillAfter(missingAfter - time.Second)
		if early := h.messages(); len(early) != 0 {
			t.Fatalf("told %+v before the rest could come", early)
		}
		until.StillAfter(time.Second + settleTime)
		h.stop()

		again := h.startAgain()
		hub.storeIn(trip, "", "f4", "c", pattern(30, 1))
		again.deliveriesFrom(hub).collectAll(t.Context(), hub)
		until.StillAfter(settleTime)
		place := h.announcer.place
		want := []message{{Title: "Trip from phone", Body: "2 of 3 files. " + place, About: receivedFiles}}
		if got := h.messages(); !slices.Equal(got, want) {
			t.Fatalf("told %+v, want %+v", got, want)
		}
		want[0].Body = "3 files. " + place
		if got := again.messages(); !slices.Equal(got, want) {
			t.Fatalf("told %+v, want %+v", got, want)
		}
	})
}

func TestAGroupCannotBeStoredWithoutRights(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.allowNewFiles(false)
	defer h.allowNewFiles(true)
	root, err := os.OpenRoot(h.directory)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	wanted := groupOf("trip-0001", "Trip", 1)
	if _, err := h.ledger.directoryFor(root, placementOf(sender, &wanted, "")); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("error = %v", err)
	}
}
