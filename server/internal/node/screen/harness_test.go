//go:build unix

package screen

import (
	"bytes"
	"context"
	"encoding/binary"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/node/adb/ownserver"
	"github.com/xicko/tsynapse/server/internal/node/screen/screentest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	patience = time.Minute
	serial   = "100.64.0.7:5555"

	cableServer = "CABLES"
)

var (
	middling = nodelink.ScreenQuality{LongestSide: 1280, BitRate: 4_000_000, FramesPerSecond: 60}
	low      = nodelink.ScreenQuality{LongestSide: 640, BitRate: 400_000, FramesPerSecond: 15}
)

type viewer struct {
	t      *testing.T
	stream *nodelink.Stream
}

func computerFor(t *testing.T, phone *screentest.Phone) (*Screens, *nodelink.Peer) {
	t.Helper()
	logger := slog.New(slog.DiscardHandler)
	holdCable := func(server string) (ownserver.Dialer, func(), error) {
		if server != cableServer {
			return nil, nil, nodelink.Errorf(nodelink.CodeUnavailable, "the phone is not on the cable any more")
		}
		return phone, func() {}, nil
	}
	screens := New("", func(context.Context) (string, error) { return phone.Program, nil }, holdCable, logger)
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
	peer := nodelink.NewPeer(connection, "n", screens.Handlers(nil), logger)
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_ = peer.Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		<-finished
	})
	return screens, <-hubs
}

func look(t *testing.T, hub *nodelink.Peer, request nodelink.ScreenOpen) *viewer {
	t.Helper()
	if request.Serial == "" {
		request.Serial = serial
	}
	if request.Quality == (nodelink.ScreenQuality{}) {
		request.Quality = middling
	}
	stream, err := hub.Open(t.Context(), nodelink.MethodADBScreen, request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stream.Close)
	opened := &viewer{t: t, stream: stream}
	if output := opened.receive(); !output.Accepted {
		t.Fatalf("the first answer is %+v, want that the phone is reached", output)
	}
	return opened
}

func (v *viewer) receive() nodelink.ScreenOutput {
	v.t.Helper()
	ctx, cancel := context.WithTimeout(v.t.Context(), patience)
	defer cancel()
	var output nodelink.ScreenOutput
	if err := v.stream.Receive(ctx, &output); err != nil {
		v.t.Fatal(err)
	}
	return output
}

func (v *viewer) sees(name string, packet []byte) {
	v.t.Helper()
	if got := v.receive(); !bytes.Equal(got.Packet, packet) {
		v.t.Fatalf("the viewer got %d bytes (skipped %v), want the %s of %d bytes", len(got.Packet), got.Skipped, name, len(packet))
	}
}

func (v *viewer) seesTheStartOf(next *screentest.Run) {
	v.t.Helper()
	size, configuration, picture := next.Resize(288, 640), next.Config(), next.Key(200)
	v.sees("size", size)
	v.sees("configuration", configuration)
	v.sees("picture", picture)
}

func (v *viewer) seesNothing() {
	v.t.Helper()
	ctx, cancel := context.WithTimeout(v.t.Context(), 200*time.Millisecond)
	defer cancel()
	var output nodelink.ScreenOutput
	if err := v.stream.Receive(ctx, &output); err == nil {
		v.t.Fatalf("the viewer got %d bytes (skipped %v), want nothing", len(output.Packet), output.Skipped)
	}
}

func (v *viewer) say(input nodelink.ScreenInput) {
	v.t.Helper()
	if err := v.stream.Send(v.t.Context(), input); err != nil {
		v.t.Fatal(err)
	}
}

func (v *viewer) ends() error {
	v.t.Helper()
	ctx, cancel := context.WithTimeout(v.t.Context(), patience)
	defer cancel()
	return v.stream.Result(ctx, nil)
}

func touch(action byte, x, y uint32, width, height uint16) []byte {
	message := make([]byte, touchBytes)
	message[0], message[1] = byte(controlTouch), action
	binary.BigEndian.PutUint64(message[2:], 1<<64-2)
	binary.BigEndian.PutUint32(message[10:], x)
	binary.BigEndian.PutUint32(message[14:], y)
	binary.BigEndian.PutUint16(message[18:], width)
	binary.BigEndian.PutUint16(message[20:], height)
	binary.BigEndian.PutUint16(message[22:], 65535)
	return message
}

func clip(text string, isPaste bool) []byte {
	message := make([]byte, clipboardStart)
	message[0] = byte(controlSetClipboard)
	if isPaste {
		message[9] = 1
	}
	binary.BigEndian.PutUint32(message[10:], uint32(len(text)))
	return append(message, text...)
}

func answered() []byte {
	return append([]byte{deviceClip, 0, 0, 0, 6}, "before"...)
}

func eventually(t *testing.T, what string, isTrue func() bool) {
	t.Helper()
	deadline := time.Now().Add(patience)
	for !isTrue() {
		if time.Now().After(deadline) {
			t.Fatalf("waited in vain until %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func pointerTo[T any](value T) *T {
	return &value
}
