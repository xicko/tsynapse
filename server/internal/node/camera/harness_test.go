package camera

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/node/camera/cameratest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const deskCamera = "usb-desk-camera"

var (
	middling = nodelink.CameraQuality{LongestSide: 640, FramesPerSecond: 30, BytesPerSecond: 2_000_000}

	quickPace = pace{closes: 50 * time.Millisecond, silence: time.Minute, longest: time.Minute, stalled: time.Minute}
)

type madeUpDesk struct {
	mutex    sync.Mutex
	happened []string
	refuses  error
	hidden   error
	gone     func(nodelink.CameraEnd)
	during   func()
	wishes   []wish
	broken   chan error
}

func (d *madeUpDesk) note(what string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.happened = append(d.happened, what)
}

func (d *madeUpDesk) saw() []string {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	return slices.Clone(d.happened)
}

func (d *madeUpDesk) counts(what string) (count int) {
	for _, one := range d.saw() {
		if one == what {
			count++
		}
	}
	return count
}

func (d *madeUpDesk) List(context.Context) nodelink.CameraList {
	return nodelink.CameraList{Items: []nodelink.Camera{{ID: deskCamera, Name: "Desk camera"}}}
}

func (d *madeUpDesk) Open(_ context.Context, _ string, wanted wish) (lens, error) {
	if d.refuses != nil {
		return nil, d.refuses
	}
	d.note("camera on")
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.wishes = append(d.wishes, wanted)
	return madeUpDeskLens{desk: d, given: wish{side: wanted.side, frames: 100}}, nil
}

func (d *madeUpDesk) Show(_ context.Context, lookers []looker, gone func(nodelink.CameraEnd)) error {
	if d.hidden != nil {
		return d.hidden
	}
	var names []string
	for _, one := range lookers {
		names = append(names, one.Device)
	}
	d.note("message " + strings.Join(names, ","))
	d.mutex.Lock()
	d.gone = gone
	d.mutex.Unlock()
	if d.during != nil {
		d.during()
	}
	return nil
}

func (d *madeUpDesk) Remove() { d.note("message gone") }

func (d *madeUpDesk) vanish(why nodelink.CameraEnd) {
	d.mutex.Lock()
	gone := d.gone
	d.mutex.Unlock()
	gone(why)
}

type madeUpDeskLens struct {
	desk  *madeUpDesk
	given wish
}

func (l madeUpDeskLens) Gives() wish { return l.given }

func (l madeUpDeskLens) Watch(ctx context.Context, see func(frame)) error {
	ticks := time.NewTicker(5 * time.Millisecond)
	defer ticks.Stop()
	picture := cameratest.JPEG(l.given.side, l.given.side*9/16, 1)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-l.desk.broken:
			return err
		case <-ticks.C:
			see(frame{format: MJPG, data: picture})
		}
	}
}

func (l madeUpDeskLens) Close() { l.desk.note("camera off") }

func newDesk() *madeUpDesk {
	return &madeUpDesk{broken: make(chan error, 1)}
}

func linked(t *testing.T, cameras *Cameras) *nodelink.Peer {
	t.Helper()
	logger := slog.New(slog.DiscardHandler)
	hubs := make(chan *nodelink.Peer, 1)
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			t.Error(err)
			return
		}
		hub := nodelink.NewPeer(connection, "h", nil, logger)
		hubs <- hub
		_ = hub.Run(request.Context())
	}))
	t.Cleanup(server.Close)
	connection, _, err := websocket.Dial(t.Context(), strings.Replace(server.URL, "http", "ws", 1), nil)
	if err != nil {
		t.Fatal(err)
	}
	peer := nodelink.NewPeer(connection, "n", cameras.Handlers(nil), logger)
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_ = peer.Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		until.Received(t, finished)
		cameras.Close()
	})
	return until.Received(t, hubs)
}

type watching struct {
	t      *testing.T
	stream *nodelink.Stream
}

func look(t *testing.T, hub *nodelink.Peer, device string, quality nodelink.CameraQuality) *watching {
	t.Helper()
	stream, err := hub.Open(t.Context(), nodelink.MethodCameraWatch, nodelink.CameraOpen{
		CameraID: deskCamera, Quality: quality, Login: "ann@example.com", Device: device,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stream.Close)
	return &watching{t: t, stream: stream}
}

func (w *watching) next() nodelink.CameraOutput {
	w.t.Helper()
	ctx, cancel := context.WithTimeout(w.t.Context(), until.Patience())
	defer cancel()
	var output nodelink.CameraOutput
	if err := w.stream.Receive(ctx, &output); err != nil {
		w.t.Fatal(err)
	}
	return output
}

func (w *watching) begins() {
	w.t.Helper()
	if first := w.next(); !first.Accepted {
		w.t.Fatalf("the first answer is %+v, want that the camera is on", first)
	}
}

func (w *watching) sees() []byte {
	w.t.Helper()
	for {
		output := w.next()
		if output.Ended != "" {
			w.t.Fatalf("the view ended: %s", output.Ended)
		}
		if len(output.Picture) > 0 {
			w.says(nodelink.CameraInput{Acknowledged: len(output.Picture) + headLength})
			return output.Picture
		}
	}
}

func (w *watching) says(input nodelink.CameraInput) {
	w.t.Helper()
	if err := w.stream.Send(w.t.Context(), input); err != nil {
		w.t.Fatal(err)
	}
}

func (w *watching) endsWith(want nodelink.CameraEnd) {
	w.t.Helper()
	for {
		if output := w.next(); output.Ended != "" {
			if output.Ended != want {
				w.t.Fatalf("the view ended with %q, want %q", output.Ended, want)
			}
			return
		}
	}
}

func encoded(t *testing.T, value any) []byte {
	t.Helper()
	written, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return written
}
