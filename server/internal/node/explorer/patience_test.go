//go:build unix

package explorer

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/node/slowdisk"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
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

type album struct {
	*bench

	hub    *nodelink.Peer
	folder string
}

func newAlbum(t *testing.T, folder string, pictures int) *album {
	t.Helper()
	b := newBench(t)
	var drawn bytes.Buffer
	if err := jpeg.Encode(&drawn, image.NewYCbCr(image.Rect(0, 0, 800, 600), image.YCbCrSubsampleRatio420), nil); err != nil {
		t.Fatal(err)
	}
	b.write(folder + "/")
	for number := range pictures {
		if err := os.WriteFile(filepath.Join(b.home, folder, pictureName(number)), drawn.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	peers := make(chan *nodelink.Peer, 1)
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			t.Error(err)
			return
		}
		hub := nodelink.NewPeer(connection, "h", nil, slog.New(slog.DiscardHandler))
		peers <- hub
		_ = hub.Run(request.Context())
	}))
	t.Cleanup(server.Close)
	connection, _, err := websocket.Dial(t.Context(), strings.Replace(server.URL, "http", "ws", 1), nil)
	if err != nil {
		t.Fatal(err)
	}
	node := nodelink.NewPeer(connection, "n", b.executor.Handlers(nil), slog.New(slog.DiscardHandler))
	ctx, end := context.WithCancel(t.Context())
	var running sync.WaitGroup
	running.Go(func() { _ = node.Run(ctx) })
	t.Cleanup(func() {
		end()
		running.Wait()
	})
	return &album{bench: b, hub: until.Received(t, peers), folder: folder}
}

func pictureName(number int) string { return fmt.Sprintf("%03d.jpg", number) }

func (a *album) picture(ctx context.Context, name string) error {
	var small nodelink.ExplorerThumbnail
	err := a.hub.Call(ctx, nodelink.MethodExplorerThumbnail, home(a.folder+"/"+name), &small)
	if err == nil && len(small.JPEG) == 0 {
		return errors.New("it is empty")
	}
	return err
}

func TestEverySmallPictureOfALargeFolderComes(t *testing.T) {
	t.Parallel()
	const pictures = 200
	a := newAlbum(t, "Large album", pictures)
	var asking sync.WaitGroup
	for number := range pictures {
		asking.Go(func() {
			if err := a.picture(t.Context(), pictureName(number)); err != nil {
				t.Errorf("picture %d: %v", number, err)
			}
		})
	}
	asking.Wait()
}

func TestPicturesThatWereScrolledAwayHoldNobodyUp(t *testing.T) {
	t.Parallel()
	const pictures, onAScreen = 200, 20
	a := newAlbum(t, "Scrolled album", pictures)
	var asking sync.WaitGroup
	for first := 0; first < pictures; first += onAScreen {
		ctx, scrollsOn := context.WithCancel(t.Context())
		var isLeft atomic.Bool
		came := make(chan struct{}, onAScreen)
		for number := first; number < first+onAScreen; number++ {
			asking.Go(func() {
				if err := a.picture(ctx, pictureName(number)); err == nil {
					came <- struct{}{}
				} else if !isLeft.Load() {
					t.Errorf("picture %d: %v", number, err)
				}
			})
		}
		if first+onAScreen < pictures {
			until.Received(t, came)
			isLeft.Store(true)
		} else {
			asking.Wait()
		}
		scrollsOn()
	}
}

func TestSmallPicturesOnlyWaitForEachOther(t *testing.T) {
	t.Parallel()
	const folder = "Crowded by pictures"
	b := newBench(t)
	b.write(folder + "/a.png")
	leaves, begun := make(chan struct{}), make(chan struct{})
	var running sync.WaitGroup
	for range slowdisk.MostInTurn {
		running.Go(func() {
			_, _ = throughPictures(t.Context(), home(folder), func(context.Context) (struct{}, error) {
				begun <- struct{}{}
				<-leaves
				return struct{}{}, nil
			})
		})
	}
	for range slowdisk.MostInTurn {
		until.Received(t, begun)
	}
	if _, err := ask[nodelink.ExplorerDetails](b, nodelink.MethodExplorerLook, home(folder+"/a.png")); err != nil {
		t.Errorf("a look at a file waits for the pictures: %v", err)
	}
	close(leaves)
	running.Wait()
}
