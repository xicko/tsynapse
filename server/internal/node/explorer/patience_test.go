//go:build unix

package explorer

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/slowdisk"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func crowd(t *testing.T, place string) {
	t.Helper()
	leaves, begun := make(chan struct{}), sync.WaitGroup{}
	var running sync.WaitGroup
	t.Cleanup(func() {
		close(leaves)
		running.Wait()
	})
	begun.Add(slowdisk.MostAtOnce)
	for range slowdisk.MostAtOnce {
		running.Go(func() {
			_, _ = throughPlace(t.Context(), place, time.Hour, func() (struct{}, error) {
				begun.Done()
				<-leaves
				return struct{}{}, nil
			})
		})
	}
	begun.Wait()
}

func TestAFolderInUseTakesACopyFromAnotherComputer(t *testing.T) {
	t.Parallel()
	const folder = "Crowded by others"
	p := newPair(t)
	p.isNear.Store(true)
	p.from.works()
	content := p.fill("large.bin", nodelink.LargestExplorerPiece+7)
	p.into.write(folder + "/")
	var once sync.Once
	var isCrowded atomic.Bool
	p.loses = func(nodelink.ExplorerVisit) bool {
		once.Do(func() {
			crowd(t, placeOf(home(folder)))
			isCrowded.Store(true)
		})
		return false
	}
	p.from.wantDone("the copy", p.from.ended(p.sendsTo(folder, jobCopy, "large.bin").ID), 1)
	if !isCrowded.Load() || p.pieces.Load() > 0 {
		t.Errorf("the folder was crowded: %v, %d requests went straight, %d pieces through the hub", isCrowded.Load(), p.straight.Load(), p.pieces.Load())
	}
	p.into.wantContent("the copy", map[string]string{folder + "/large.bin": string(content)})
}

func TestSmallPicturesOnlyWaitForEachOther(t *testing.T) {
	t.Parallel()
	const folder = "Crowded by pictures"
	b := newBench(t)
	b.write(folder + "/a.png")
	b.zipped(folder+"/b.zip", inZip{name: "c.png", content: "c"})
	crowd(t, placeOfPictures(home(folder)))
	for _, one := range []string{"/a.png", "/b.zip/c.png"} {
		if _, err := ask[nodelink.ExplorerThumbnail](b, nodelink.MethodExplorerThumbnail, home(folder+one)); !nodelink.HasCode(err, nodelink.CodeExplorerUnreachable) {
			t.Errorf("one picture too many, %s, gets %v", one, err)
		}
	}
	if _, err := ask[nodelink.ExplorerDetails](b, nodelink.MethodExplorerLook, home(folder+"/a.png")); err != nil {
		t.Errorf("a look at a file waits for the pictures: %v", err)
	}
}
