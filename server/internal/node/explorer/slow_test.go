//go:build unix

package explorer

import (
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) hangs(folder string) {
	b.Helper()
	dead, whole := make(chan struct{}), filepath.Join(b.home, folder)
	b.Cleanup(func() { close(dead) })
	hanging := func(ask func(string) (fs.FileInfo, error)) func(string) (fs.FileInfo, error) {
		return func(path string) (fs.FileInfo, error) {
			real, err := filepath.EvalSymlinks(path)
			if err == nil && (real == whole || strings.HasPrefix(real, whole+"/")) {
				<-dead
			}
			return ask(path)
		}
	}
	known := b.executor.computer.facts
	b.executor.computer.facts = facts{stat: hanging(known.stat), lstat: hanging(known.lstat)}
}

func TestADeadDriveClosesNoOtherPlace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newBench(t)
		b.write("Documents/", "stick/a.txt")
		b.disks = []string{filepath.Join(b.home, "stick")}
		b.hangs("Documents")
		began := time.Now()
		for range 20 {
			for _, id := range []string{kindSystem, diskPrefix + b.disks[0]} {
				asked := nodelink.ExplorerList{ExplorerSpot: nodelink.ExplorerSpot{PlaceID: id}, Limit: 1}
				if _, err := ask[nodelink.ExplorerFolder](b, nodelink.MethodExplorerList, asked); err != nil {
					t.Fatalf("%s: %v", id, err)
				}
			}
		}
		if waited := time.Since(began); waited != 0 {
			t.Errorf("healthy places waited %s", waited)
		}
		for range 20 {
			_, err := ask[nodelink.ExplorerFolder](b, nodelink.MethodExplorerList, nodelink.ExplorerList{ExplorerSpot: nodelink.ExplorerSpot{PlaceID: "documents"}, Limit: 1})
			b.wantRefused("the dead one", err, nodelink.CodeExplorerUnreachable)
		}
		for range 20 {
			_, err := b.list(in("Documents"))
			b.wantRefused("the dead one inside of home", err, nodelink.CodeExplorerUnreachable)
		}
		if _, err := b.list(nodelink.ExplorerList{}); err != nil {
			t.Errorf("home closed with it: %v", err)
		}
		began = time.Now()
		told, err := ask[nodelink.ExplorerPlaces](b, nodelink.MethodExplorerPlaces, struct{}{})
		if err != nil || len(told.Items) != 4 || time.Since(began) > spacePatience {
			t.Errorf("the places are %+v, %v after %s", told, err, time.Since(began))
		}
	})
}

func TestWhatHangsInAFolderIsShownWithoutItsDetails(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newBench(t)
		b.write("drive/deep/", "file.txt", "near/")
		for _, name := range []string{"far 1", "far 2", "far 3", "far 4", "far 5"} {
			b.link("drive/deep", name)
		}
		b.link("/dev/null/..", "a broken one")
		b.link("/", "root")
		b.hangs("drive")
		began := time.Now()
		folder, err := b.list(nodelink.ExplorerList{})
		if want := []string{"drive", "near", "root", "a broken one", "far 1", "far 2", "far 3", "far 4", "far 5", "file.txt"}; err != nil || !slices.Equal(namesOf(folder), want) {
			t.Fatalf("the folder has %q, %v", namesOf(folder), err)
		}
		if waited := time.Since(began); waited != (1+mostSlow)*entryPatience {
			t.Errorf("it took %s", waited)
		}
		drive, near, root, broken, far := folder.Items[0], folder.Items[1], folder.Items[2], folder.Items[3], folder.Items[4]
		if drive.Kind != kindFolder || drive.ChangedAt != nil || near.ChangedAt == nil {
			t.Errorf("the drive is %+v, and the folder beside it %+v", drive, near)
		}
		if far.Kind != kindLink || far.LeadsTo != "" || broken.LeadsTo != toNothing || root.LeadsTo != kindFolder {
			t.Errorf("the links are %+v, %+v and %+v", far, broken, root)
		}
	})
}
