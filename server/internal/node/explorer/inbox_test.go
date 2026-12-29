//go:build unix

package explorer

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/files"
	"github.com/xicko/tsynapse/server/internal/node/servers/serverstest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type letterbox struct {
	folder  string
	isShut  bool
	wishes  []nodelink.ExplorerSpot
	resumed chan struct{}
}

func (l *letterbox) Folder() (string, bool) { return l.folder, !l.isShut }

func (l *letterbox) Wish(_ string, _ []string, to nodelink.ExplorerSpot) {
	l.wishes = append(l.wishes, to)
}

func (l *letterbox) Resume() { l.resumed <- struct{}{} }

func (b *bench) receives() *letterbox {
	b.write("Received/")
	box := &letterbox{folder: filepath.Join(b.home, "Received"), resumed: make(chan struct{}, 1)}
	b.executor.TakeFrom(box)
	return box
}

func (b *bench) expect(to nodelink.ExplorerSpot) error {
	b.Helper()
	_, err := ask[struct{}](b, nodelink.MethodExplorerExpect, nodelink.ExplorerExpected{SenderID: "n-phone", Keys: []string{"made-up-key"}, To: to})
	return err
}

func (b *bench) carried(to nodelink.ExplorerSpot, came ...files.Came) nodelink.ExplorerJob {
	b.Helper()
	if err := b.executor.Carry(b.Context(), came, to); err != nil {
		b.Fatal(err)
	}
	told, err := ask[nodelink.ExplorerJobs](b, nodelink.MethodExplorerJobs, struct{}{})
	if err != nil {
		b.Fatal(err)
	}
	return b.ended(told.Items[0].ID)
}

func (b *bench) wantIn(folder string, want ...string) {
	b.Helper()
	if left := b.left(folder); !slices.Equal(left, want) {
		b.Errorf("%s holds %q, want %q", folder, left, want)
	}
}

func TestOnlyAFolderThatTakesFilesIsPromised(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("Trip/a.txt", ".config/tsynapse/node.env")
	b.wantRefused("a computer that receives nothing", b.expect(home("Trip")), nodelink.CodeExplorerUnsupported)
	box := b.receives()
	b.wantRefused("a file", b.expect(home("Trip/a.txt")), nodelink.CodeExplorerUnsupported)
	b.wantRefused("nothing", b.expect(home("Gone")), nodelink.CodeExplorerMissing)
	b.wantRefused("the folder of tsynapse", b.expect(home(".config/tsynapse")), nodelink.CodeExplorerDenied)
	if os.Getuid() != 0 {
		b.write("Closed/")
		if err := os.Chmod(filepath.Join(b.home, "Closed"), 0o500); err != nil {
			t.Fatal(err)
		}
		b.wantRefused("a folder that can only be read", b.expect(home("Closed")), nodelink.CodeExplorerDenied)
	}
	if len(box.wishes) != 0 {
		t.Errorf("promised %+v", box.wishes)
	}
	if err := b.expect(home("Trip")); err != nil || len(box.wishes) != 1 {
		t.Errorf("a folder: %+v, %v", box.wishes, err)
	}
	box.isShut = true
	b.wantRefused("a computer that stopped receiving", b.expect(home("Trip")), nodelink.CodeExplorerUnsupported)
}

func TestWhatArrivedMovesUnderItsOwnName(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("Trip/b.txt", "Received/a (2).txt", "Received/b.txt", "Received/Day (3)/c.txt", "Received/stays.txt")
	box := b.receives()
	if err := b.executor.Carry(t.Context(), nil, home("Trip")); err == nil {
		t.Error("an explorer that is off carries files")
	}
	b.works()
	until.Received(t, box.resumed)
	at := func(name string) string { return filepath.Join(box.folder, name) }
	told := b.carried(home("Trip"), files.Came{Path: at("a (2).txt"), As: "a.txt"}, files.Came{Path: at("b.txt"), As: "b.txt"}, files.Came{Path: at("Day (3)"), As: "Day"})
	if told.State != jobDone || told.ProblemCount != 0 || told.Names[0] != "a.txt" {
		t.Errorf("the job ended as %+v", told)
	}
	b.wantIn("Received", "stays.txt")
	b.wantIn("Trip", "Day", "a.txt", "b (2).txt", "b.txt")
	b.wantIn("Trip/Day", "c.txt")
	b.executor.TurnOff()
	if b.executor.Carries() {
		t.Error("it carries files after it was turned off")
	}
}

func TestWhatArrivedGoesOnToAServer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("far/Trip/", "Received/a (2).txt")
	box := b.receives()
	b.works()
	place := b.keep(b.attic(serverstest.ServeSFTP(t, filepath.Join(b.home, "far"))))
	to := nodelink.ExplorerSpot{PlaceID: place.ID, Path: "Trip"}
	if err := b.expect(to); err != nil {
		t.Fatal(err)
	}
	if told := b.carried(to, files.Came{Path: filepath.Join(box.folder, "a (2).txt"), As: "a.txt"}); told.State != jobDone {
		t.Errorf("the job ended as %+v", told)
	}
	b.wantIn("Received")
	b.wantIn("far/Trip", "a.txt")
}
