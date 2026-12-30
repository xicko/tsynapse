//go:build unix

package explorer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/servers"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type bench struct {
	*testing.T

	home     string
	state    string
	disks    []string
	pauses   pauses
	piece    int64
	executor *Executor
}

func newBench(t *testing.T) *bench {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	b := &bench{T: t, home: home, state: t.TempDir(), executor: New(config.Node{}, slog.New(slog.DiscardHandler))}
	b.executor.computer = computer{
		home: home,
		usual: func() []place {
			return []place{{id: "documents", kind: "documents", root: filepath.Join(home, "Documents")}, {id: "music", kind: "music", root: home}}
		},
		mounts:  func(context.Context) []string { return b.disks },
		guarded: func() []string { return nil },
		own:     filepath.Join(home, ".config", "tsynapse"),
		facts:   facts{stat: os.Stat, lstat: os.Lstat},
	}
	b.reopen()
	t.Cleanup(func() { b.executor.Close() })
	return b
}

func (b *bench) reopen() {
	b.Helper()
	known, err := openBook(b.state, servers.NewPool(servers.Connect))
	if err != nil {
		b.Fatal(err)
	}
	if b.executor.book != nil {
		b.executor.book.close()
	}
	b.executor.book = known
	visiting, err := openGuests(b.state, b.executor.logger)
	if err != nil {
		b.Fatal(err)
	}
	if b.executor.guests != nil {
		b.executor.guests.close()
	}
	b.executor.guests = visiting
	if b.executor.doorway == nil {
		b.executor.doorway = b.executor.newDoorway(nil)
	}
}

func (b *bench) write(paths ...string) {
	b.Helper()
	for _, path := range paths {
		full := filepath.Join(b.home, path)
		err := os.MkdirAll(filepath.Dir(full), 0o700)
		if err == nil && !strings.HasSuffix(path, "/") {
			err = os.WriteFile(full, []byte(path), 0o600)
		} else if err == nil {
			err = os.MkdirAll(full, 0o700)
		}
		if err != nil {
			b.Fatal(err)
		}
	}
}

func (b *bench) link(target, path string) {
	b.Helper()
	if err := os.Symlink(target, filepath.Join(b.home, path)); err != nil {
		b.Fatal(err)
	}
}

func ask[Answer any](b *bench, method string, asked any) (Answer, error) {
	b.Helper()
	body, err := json.Marshal(asked)
	if err != nil {
		b.Fatal(err)
	}
	var answer Answer
	told, err := b.executor.Handlers(nil)[method](b.Context(), body, nil)
	if err != nil {
		return answer, err
	}
	answer, isAnswer := told.(Answer)
	if !isAnswer {
		b.Fatalf("%s answers with %T", method, told)
	}
	return answer, nil
}

func (b *bench) list(asked nodelink.ExplorerList) (nodelink.ExplorerFolder, error) {
	b.Helper()
	asked.PlaceID = "home"
	if asked.Limit == 0 {
		asked.Limit = 200
	}
	return ask[nodelink.ExplorerFolder](b, nodelink.MethodExplorerList, asked)
}

func in(path string) nodelink.ExplorerList {
	return nodelink.ExplorerList{ExplorerSpot: nodelink.ExplorerSpot{Path: path}}
}

func namesOf(folder nodelink.ExplorerFolder) []string {
	names := []string{}
	for _, entry := range folder.Items {
		names = append(names, entry.Name)
	}
	return names
}

func (b *bench) wantRefused(what string, err error, code nodelink.Code) {
	b.Helper()
	if !nodelink.HasCode(err, code) {
		b.Errorf("%s: %v, want %s", what, err, code)
	}
}

func TestAFolderComesInTheOrderThatPeopleCount(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("10.jpg", "2.jpg", "B.txt", "a.txt", ".hidden", "Zoo/", "album/")
	b.link("album", "to album")
	b.link("nowhere", "broken")
	for _, step := range []struct {
		asked nodelink.ExplorerList
		want  []string
	}{
		{nodelink.ExplorerList{}, []string{"album", "to album", "Zoo", "2.jpg", "10.jpg", "a.txt", "B.txt", "broken"}},
		{nodelink.ExplorerList{Descending: true}, []string{"Zoo", "to album", "album", "broken", "B.txt", "a.txt", "10.jpg", "2.jpg"}},
		{nodelink.ExplorerList{Sort: "kind"}, []string{"album", "to album", "Zoo", "broken", "2.jpg", "10.jpg", "a.txt", "B.txt"}},
		{nodelink.ExplorerList{Search: "TXT b", Hidden: true}, []string{"B.txt"}},
		{nodelink.ExplorerList{Search: "hid", Hidden: true}, []string{".hidden"}},
		{nodelink.ExplorerList{Search: "hid"}, []string{}},
	} {
		folder, err := b.list(step.asked)
		if got := namesOf(folder); err != nil || !slices.Equal(got, step.want) || folder.Total != len(step.want) || !folder.CanWrite {
			t.Errorf("%+v gives %q, %v, want %q", step.asked, got, err, step.want)
		}
	}
	folder, _ := b.list(nodelink.ExplorerList{})
	album, broken, picture := folder.Items[1], folder.Items[7], folder.Items[3]
	if album.Kind != kindLink || album.LeadsTo != kindFolder || broken.LeadsTo != toNothing || picture.Kind != kindFile || *picture.SizeBytes != 5 || picture.ChangedAt == nil {
		t.Errorf("the entries are %+v, %+v and %+v", album, broken, picture)
	}
}

func TestALargeFolderComesInPagesOfOneMoment(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	for number := range 5 {
		b.write(fmt.Sprintf("%d.txt", number))
	}
	first, err := b.list(nodelink.ExplorerList{Limit: 2})
	if err != nil || first.Total != 5 || first.NextCursor == "" {
		t.Fatalf("the first page is %+v, %v", first, err)
	}
	b.write("0a.txt")
	second, err := b.list(nodelink.ExplorerList{Limit: 2, Cursor: first.NextCursor})
	if err != nil || !slices.Equal(namesOf(second), []string{"2.txt", "3.txt"}) {
		t.Fatalf("the second page is %+v, %v", second, err)
	}
	last, err := b.list(nodelink.ExplorerList{Limit: 2, Cursor: second.NextCursor})
	if err != nil || !slices.Equal(namesOf(last), []string{"4.txt"}) || last.NextCursor != "" {
		t.Fatalf("the last page is %+v, %v", last, err)
	}
	b.write("other/")
	for _, cursor := range []string{"unknown.2", "x", strings.Replace(first.NextCursor, ".2", ".9", 1), strings.Replace(first.NextCursor, ".2", ".-1", 1)} {
		_, err := b.list(nodelink.ExplorerList{Cursor: cursor})
		b.wantRefused(cursor, err, nodelink.CodeExplorerStale)
	}
	_, err = b.list(nodelink.ExplorerList{ExplorerSpot: nodelink.ExplorerSpot{Path: "other"}, Cursor: first.NextCursor})
	b.wantRefused("the cursor of another folder", err, nodelink.CodeExplorerStale)
	for range mostKept {
		if _, err := b.list(nodelink.ExplorerList{Limit: 1}); err != nil {
			t.Fatal(err)
		}
	}
	_, err = b.list(nodelink.ExplorerList{Cursor: first.NextCursor})
	b.wantRefused("a list from long ago", err, nodelink.CodeExplorerStale)
}

func TestAKeptListIsForgotten(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		kept := newLists()
		id := kept.keep(&list{entries: make([]nodelink.ExplorerEntry, 3)})
		until.StillAfter(keptFor - time.Second)
		if _, _, _, isKnown := kept.next(nodelink.ExplorerSpot{}, id+".1"); !isKnown {
			t.Fatal("the list went away too early")
		}
		until.StillAfter(keptFor - time.Second)
		if _, _, _, isKnown := kept.next(nodelink.ExplorerSpot{}, id+".1"); !isKnown {
			t.Fatal("a list that is read went away")
		}
		until.StillAfter(keptFor)
		synctest.Wait()
		if len(kept.kept)+len(kept.order)+kept.rows != 0 {
			t.Fatalf("%d lists with %d entries stay", len(kept.kept), kept.rows)
		}
	})
}

func TestTheFolderOfTsynapseStaysClosed(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write(".config/tsynapse/node.env", ".config/tsynapse/deep/a", ".config/other/", "hub/hub.env", "hub/backups/b", "visible.txt")
	b.link(".config/tsynapse", "innocent")
	b.link("innocent/deep", "second")
	b.link(".config/tsynapse/node.env", "key")
	b.link("hub/backups", "old")
	for _, path := range []string{".config/tsynapse", ".config/tsynapse/deep", "innocent", "innocent/deep", "second", "hub", "hub/backups", "old"} {
		_, err := b.list(in(path))
		b.wantRefused("list "+path, err, nodelink.CodeExplorerDenied)
	}
	for _, path := range []string{".config/tsynapse", ".config/tsynapse/node.env", "innocent/node.env", "second/a", "hub/hub.env", "old/b"} {
		_, err := ask[nodelink.ExplorerDetails](b, nodelink.MethodExplorerLook, nodelink.ExplorerSpot{PlaceID: "home", Path: path})
		b.wantRefused("look at "+path, err, nodelink.CodeExplorerDenied)
	}
	beside, err := b.list(nodelink.ExplorerList{ExplorerSpot: nodelink.ExplorerSpot{Path: ".config"}, Hidden: true})
	if err != nil || !slices.Equal(namesOf(beside), []string{"other"}) {
		t.Errorf("beside it lies %q, %v", namesOf(beside), err)
	}
	throughSystem := nodelink.ExplorerList{ExplorerSpot: nodelink.ExplorerSpot{PlaceID: kindSystem, Path: strings.TrimPrefix(b.home, "/") + "/.config/tsynapse"}, Limit: 1}
	_, err = ask[nodelink.ExplorerFolder](b, nodelink.MethodExplorerList, throughSystem)
	b.wantRefused("from the root of the disk", err, nodelink.CodeExplorerDenied)
}

func TestTheFoldersOfAnotherTsynapseStayClosed(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("windows/tsynapse/node.env", "windows/tsynapse/old/node.env.1", "windows/com.xicko.tsynapse.desktop/settings.json", ".tsynapse-release/signing-key.pem", ".TSYNAPSE-RELEASE.a1/key", "windows/open.txt")
	b.link("windows/tsynapse/old", "old")
	b.link(".tsynapse-release", "keys")
	for _, path := range []string{"windows/tsynapse", "windows/tsynapse/old", "old", "windows/com.xicko.tsynapse.desktop", ".tsynapse-release", ".TSYNAPSE-RELEASE.a1", "keys"} {
		_, err := b.list(in(path))
		b.wantRefused("list "+path, err, nodelink.CodeExplorerDenied)
	}
	for _, path := range []string{"windows/tsynapse/node.env", "old/node.env.1", "windows/com.xicko.tsynapse.desktop/settings.json", "keys/signing-key.pem"} {
		_, err := ask[nodelink.ExplorerOpened](b, nodelink.MethodExplorerOpen, home(path))
		b.wantRefused("open "+path, err, nodelink.CodeExplorerDenied)
	}
	beside, err := b.list(nodelink.ExplorerList{ExplorerSpot: nodelink.ExplorerSpot{Path: "windows"}, Hidden: true})
	if err != nil || !slices.Equal(namesOf(beside), []string{"tsynapse", "open.txt"}) {
		t.Errorf("beside them lies %q, %v", namesOf(beside), err)
	}
}

func TestWhatIsNoFolderSaysSo(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("file.txt", "locked/a", "gone-disk/a")
	b.link("circle", "circle")
	b.link(".", "itself")
	if err := os.Chmod(filepath.Join(b.home, "locked"), 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(b.home, "locked"), 0o700) })
	for path, code := range map[string]nodelink.Code{
		"nothing": nodelink.CodeExplorerMissing, "file.txt": nodelink.CodeExplorerUnsupported, "file.txt/a": nodelink.CodeExplorerUnsupported,
		"circle": nodelink.CodeExplorerFailed, "../": nodelink.CodeExplorerBadName, "/etc": nodelink.CodeExplorerBadName, "a‛zz": nodelink.CodeExplorerBadName,
		strings.Repeat("a", 300): nodelink.CodeExplorerBadName,
	} {
		_, err := b.list(in(path))
		b.wantRefused(path, err, code)
	}
	if _, err := os.ReadDir(filepath.Join(b.home, "locked")); err != nil {
		_, err := b.list(in("locked"))
		b.wantRefused("locked", err, nodelink.CodeExplorerDenied)
	}
	if again, err := b.list(in("itself/itself/itself")); err != nil || again.Total < 5 {
		t.Errorf("a link to its own folder gives %+v, %v", again, err)
	}
	disk := filepath.Join(b.home, "gone-disk")
	b.disks = []string{disk}
	asked := nodelink.ExplorerList{ExplorerSpot: nodelink.ExplorerSpot{PlaceID: diskPrefix + disk}, Limit: 9}
	if folder, err := ask[nodelink.ExplorerFolder](b, nodelink.MethodExplorerList, asked); err != nil || folder.Total != 1 {
		t.Errorf("a disk has %+v, %v", folder, err)
	}
	b.disks = nil
	_, err := ask[nodelink.ExplorerFolder](b, nodelink.MethodExplorerList, asked)
	b.wantRefused("a disk that was taken out", err, nodelink.CodeExplorerGone)
}

func TestAFileWithAnOldNameCanBeOpened(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("macOS takes only names in UTF-8")
	}
	t.Parallel()
	b := newBench(t)
	b.write("caf\xe9/a\nb.txt")
	folder, err := b.list(nodelink.ExplorerList{})
	if errors.Is(err, os.ErrInvalid) || len(folder.Items) != 1 {
		t.Skip("this disk takes only names in UTF-8")
	}
	inside, err := b.list(in(folder.Items[0].Name))
	if err != nil || folder.Items[0].Name != "caf‛E9" || !slices.Equal(namesOf(inside), []string{"a\nb.txt"}) {
		t.Fatalf("%q has %q, %v", folder.Items[0].Name, namesOf(inside), err)
	}
}

func TestTheDetailsOfALinkAreItsOwn(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("deep/file.txt")
	b.link("deep/file.txt", "short")
	told, err := ask[nodelink.ExplorerDetails](b, nodelink.MethodExplorerLook, nodelink.ExplorerSpot{PlaceID: "home", Path: "short"})
	if err != nil || told.Kind != kindLink || told.LeadsTo != kindFile || told.Target != "deep/file.txt" || told.Folder != b.home || told.SizeBytes != nil {
		t.Errorf("the link is %+v, %v", told, err)
	}
	root, err := ask[nodelink.ExplorerDetails](b, nodelink.MethodExplorerLook, nodelink.ExplorerSpot{PlaceID: "home"})
	if err != nil || root.Kind != kindFolder || root.Name != filepath.Base(b.home) {
		t.Errorf("the place is %+v, %v", root, err)
	}
}

func TestThePlacesOfAComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("Documents/", "stick/")
	b.disks = []string{filepath.Join(b.home, "stick")}
	b.executor.computer.guarded = func() []string { return []string{filepath.Join(b.home, "documents")} }
	told, err := ask[nodelink.ExplorerPlaces](b, nodelink.MethodExplorerPlaces, struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, one := range told.Items {
		got = append(got, one.Kind+" "+one.Name+" "+one.State)
	}
	if want := []string{"home  ready", "documents  needs_right", "disk stick ready", "system  ready"}; !slices.Equal(got, want) {
		t.Errorf("the places are %q, want %q", got, want)
	}
	if home := told.Items[0]; home.TotalBytes == nil || *home.TotalBytes == 0 || home.Folder != b.home {
		t.Errorf("home is %+v", home)
	}
	_, err = ask[nodelink.ExplorerFolder](b, nodelink.MethodExplorerList, nodelink.ExplorerList{ExplorerSpot: nodelink.ExplorerSpot{PlaceID: "documents"}, Limit: 1})
	b.wantRefused("a folder that macOS guards", err, nodelink.CodeExplorerDenied)
}

func TestTheMarkOfAFolderStandsForWhatWasSeen(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("a.txt", "b.txt", ".hidden", "elsewhere/old.txt")
	mark := func(asked nodelink.ExplorerList) string {
		t.Helper()
		folder, err := b.list(asked)
		if err != nil || folder.Mark == "" {
			t.Fatalf("the folder is %+v, %v", folder, err)
		}
		return folder.Mark
	}
	seen := mark(nodelink.ExplorerList{})
	if mark(nodelink.ExplorerList{Sort: "size", Descending: true, Limit: 1}) != seen {
		t.Error("another order gives another mark")
	}
	if mark(nodelink.ExplorerList{Hidden: true}) == seen || mark(nodelink.ExplorerList{Search: "a"}) == seen {
		t.Error("another choice has the same mark")
	}
	long := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	old := filepath.Join(b.home, "elsewhere", "old.txt")
	if err := errors.Join(os.Chtimes(old, long, long), os.Rename(old, filepath.Join(b.home, "old.txt"))); err != nil {
		t.Fatal(err)
	}
	moved := mark(nodelink.ExplorerList{Search: "txt"})
	if err := os.Remove(filepath.Join(b.home, "old.txt")); err != nil {
		t.Fatal(err)
	}
	if mark(nodelink.ExplorerList{Search: "txt"}) == moved {
		t.Error("a file that was moved in with an old time is not noticed")
	}
}

func TestAPathOfAnotherSystemIsRefusedOnWindows(t *testing.T) {
	t.Parallel()
	for path, want := range map[string]bool{"a/b.txt": true, "": true, `..\..\x`: false, `C:\x`: false, "a:stream": false, "what?.txt": false, "a/nul.txt": false, "tsynapse./a": false, "a /b": false, "a/com10": true} {
		if got := isPossibleOnWindows(path); got != want {
			t.Errorf("%q is possible on Windows: %v", path, got)
		}
	}
}
