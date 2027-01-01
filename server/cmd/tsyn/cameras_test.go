package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/camera"
	"github.com/xicko/tsynapse/server/internal/node/update"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/printed/printedtest"
	"github.com/xicko/tsynapse/server/internal/until"
)

type hubOfOffers struct {
	address string

	mutex   sync.Mutex
	peer    *nodelink.Peer
	hellos  int
	offered []nodelink.Capability
}

func (h *hubOfOffers) hears(isHello bool) nodelink.Handler {
	return func(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
		var said nodelink.Offer
		if err := json.Unmarshal(body, &said); err != nil {
			return nil, err
		}
		h.mutex.Lock()
		defer h.mutex.Unlock()
		h.offered = said.Capabilities
		if isHello {
			h.hellos++
		}
		return nodelink.Welcome{}, nil
	}
}

func (h *hubOfOffers) link(response http.ResponseWriter, request *http.Request) {
	connection, err := websocket.Accept(response, request, nil)
	if err != nil {
		return
	}
	peer := nodelink.NewPeer(connection, "h", map[string]nodelink.Handler{
		nodelink.MethodHello: h.hears(true),
		nodelink.MethodOffer: h.hears(false),
	}, slog.New(slog.DiscardHandler))
	h.mutex.Lock()
	h.peer = peer
	h.mutex.Unlock()
	_ = peer.Run(request.Context())
}

func (h *hubOfOffers) wants(t *testing.T, capabilities ...nodelink.Capability) {
	t.Helper()
	until.True(t, "the hub hears what is offered", func() bool {
		h.mutex.Lock()
		defer h.mutex.Unlock()
		return slices.Equal(h.offered, capabilities)
	})
}

func startHubOfOffers(t *testing.T) *hubOfOffers {
	t.Helper()
	started := &hubOfOffers{}
	pages := http.NewServeMux()
	pages.HandleFunc("/api/v1/nodes/link", started.link)
	server := httptest.NewServer(pages)
	t.Cleanup(server.Close)
	started.address = server.URL
	return started
}

func giveCameras(t *testing.T, app *camera.App, key string) *websocket.Conn {
	t.Helper()
	server := httptest.NewServer(app)
	t.Cleanup(server.Close)
	socket, _, err := websocket.Dial(t.Context(), strings.Replace(server.URL, "http", "ws", 1), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = socket.CloseNow() })
	says := func(message any) {
		if err := wsjson.Write(t.Context(), socket, message); err != nil {
			t.Fatal(err)
		}
	}
	challenge := strings.Repeat("0f", sha256.Size)
	says(map[string]string{"challenge": challenge})
	var node struct{ Challenge string }
	if err := wsjson.Read(t.Context(), socket, &node); err != nil {
		t.Fatal(err)
	}
	proof := hmac.New(sha256.New, []byte(key))
	_, _ = io.WriteString(proof, strings.Join([]string{"app", server.Listener.Addr().String(), challenge, node.Challenge}, "\n"))
	says(map[string]string{"proof": hex.EncodeToString(proof.Sum(nil))})
	says(map[string]any{"cameras": []nodelink.Camera{{ID: "built-in", Name: "Built-in camera"}}})
	return socket
}

func TestTheCameraIsOfferedAsLongAsTheAppGivesIt(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("XDG_CACHE_HOME", home)
	hub := startHubOfOffers(t)
	log := &printedtest.Buffer{}
	logger := slog.New(slog.NewJSONHandler(log, nil))
	here := &computer{
		settings: config.Node{HubURL: hub.address, Capabilities: []string{"wake"}, StateDir: home},
		output:   io.Discard, logger: logger, care: update.Never(startedByHand), app: camera.NewApp(logger), changed: make(chan struct{}, 1),
	}
	ctx, stop := context.WithCancel(t.Context())
	ended := make(chan error, 1)
	go func() { ended <- here.run(ctx) }()
	defer func() {
		stop()
		if err := until.Received(t, ended); err != nil {
			t.Error(err)
		}
	}()
	hub.wants(t, nodelink.CapabilityWake)

	_ = giveCameras(t, here.app, "another key")
	until.True(t, "a program without the key is refused", func() bool { return log.Count("did not prove") == 1 })
	hub.wants(t, nodelink.CapabilityWake)

	app := giveCameras(t, here.app, here.app.Key())
	until.True(t, "the app is there", here.app.IsThere)
	if !camera.NeedsApp {
		here.adapt(config.Live{Capabilities: []string{"wake"}, StayAwake: true})
		if offered := here.offered().Capabilities; !slices.Equal(offered, []string{"wake"}) {
			t.Errorf("a node that reads the camera itself offers %v because of an app", offered)
		}
		return
	}
	hub.wants(t, nodelink.CapabilityWake, nodelink.CapabilityCamera)
	here.adapt(config.Live{Capabilities: []string{"wake"}, StayAwake: true})
	hub.wants(t, nodelink.CapabilityWake, nodelink.CapabilityCamera)
	endsAsClosed(t, hub.peer, app)
	hub.wants(t, nodelink.CapabilityWake)

	if kept := here.current().Capabilities; slices.Contains(kept, "camera") {
		t.Errorf("the settings became %v", kept)
	}
	if hub.hellos != 1 || log.Count(`"a capability was turned off","capability":"wake"`) != 0 {
		t.Errorf("the node linked %d times: %s", hub.hellos, log)
	}
}

func endsAsClosed(t *testing.T, hub *nodelink.Peer, app *websocket.Conn) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), patience)
	defer cancel()
	look, err := hub.Open(ctx, nodelink.MethodCameraWatch, nodelink.CameraOpen{
		CameraID: "built-in", Login: "ann@example.com", Device: "phone",
		Quality: nodelink.CameraQuality{LongestSide: 640, FramesPerSecond: 10, BytesPerSecond: 200_000},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer look.Close()
	var asked struct {
		Show struct{ Number uint32 }
		Open struct{ Number uint32 }
	}
	for _, answer := range []func() any{
		func() any { return map[string]uint32{"shown": asked.Show.Number} },
		func() any { return map[string]uint32{"opened": asked.Open.Number} },
	} {
		if err := wsjson.Read(ctx, app, &asked); err != nil {
			t.Fatal(err)
		}
		if err := wsjson.Write(ctx, app, answer()); err != nil {
			t.Fatal(err)
		}
	}
	_ = app.CloseNow()
	for {
		var output nodelink.CameraOutput
		if err := look.Receive(ctx, &output); err != nil {
			t.Fatal(err)
		}
		if output.Ended != "" {
			if output.Ended != nodelink.CameraAppClosed {
				t.Errorf("the look ended with %s", output.Ended)
			}
			return
		}
	}
}
