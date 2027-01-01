package cameras

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/printed/printedtest"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	studio   = "studio"
	builtIn  = "built-in"
	attempt  = "0E3C4A0B-7C1B-4B6E-9F0A-52C0D5A1E7F1"
	me       = "me@example.com"
	stranger = "you@example.com"
)

var (
	patience = until.Patience()
	phone    = identity.Caller{Login: me, DeviceID: "phone"}
	tablet   = identity.Caller{Login: me, DeviceID: "tablet"}
	laptop   = identity.Caller{Login: me, DeviceID: "laptop"}
	visitor  = identity.Caller{Login: stranger, DeviceID: "other"}
	server   = identity.Caller{DeviceID: "server", Tags: []string{"tag:server"}}
	callers  = []identity.Caller{phone, tablet, laptop, visitor, server}
)

type rig struct {
	t       *testing.T
	fixture *coretest.Fixture
	service *Service
	access  *access
	address string
	actors  *actors
	refusal nodelink.CameraEnd
	opened  chan *camera
	log     printedtest.Buffer
}

type actors struct {
	core.Audit
	ended chan identity.Caller
}

func (a *actors) Record(ctx context.Context, action, target string, outcome core.Outcome) error {
	if action == closeAction {
		caller, _ := identity.FromContext(ctx)
		a.ended <- caller
	}
	return a.Audit.Record(ctx, action, target, outcome)
}

type access struct {
	core.Devices
	isTaken atomic.Bool
}

func (a *access) Find(ctx context.Context, deviceID string) (core.Device, error) {
	device, err := a.Devices.Find(ctx, deviceID)
	device.HasNoAccess = deviceID == phone.DeviceID && a.isTaken.Load()
	return device, err
}

type camera struct {
	t       *testing.T
	asked   nodelink.CameraOpen
	stream  *nodelink.Stream
	context context.Context
}

func newRig(t *testing.T) *rig {
	t.Helper()
	r := &rig{t: t, fixture: coretest.New(nil), opened: make(chan *camera, 8)}
	registry := nodelink.NewRegistry()
	r.fixture.Dependencies.Nodes = registry
	r.fixture.Dependencies.Config = config.Hub{Environment: config.Production, AllowedLogins: []string{me, stranger}}
	r.fixture.Consents.Phones = []string{phone.DeviceID, tablet.DeviceID, visitor.DeviceID, server.DeviceID}
	r.fixture.Devices.Items = []core.Device{{ID: studio, Name: "studio.example.ts.net", OwnerLogin: "Me@example.com"}, {ID: "rack", OwnerLogin: ""}, {ID: "away", OwnerLogin: me}}
	for _, caller := range callers {
		r.fixture.Devices.Items = append(r.fixture.Devices.Items, core.Device{ID: caller.DeviceID, Name: caller.DeviceID + ".example.ts.net", OwnerLogin: caller.Login})
	}
	r.access = &access{Devices: r.fixture.Dependencies.Devices}
	r.fixture.Dependencies.Devices = r.access
	r.actors = &actors{Audit: r.fixture.Dependencies.Audit, ended: make(chan identity.Caller, 9)}
	r.fixture.Dependencies.Audit = r.actors
	r.fixture.Dependencies.Logger = slog.New(slog.NewTextHandler(&r.log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	r.service = New(r.fixture.Dependencies)
	r.service.limits = limits{unseen: patience, left: patience, ping: patience, silence: patience}
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		_ = r.service.Run(ctx)
	}()
	router := chi.NewRouter()
	router.Get("/link/{nodeID}", func(response http.ResponseWriter, request *http.Request) {
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			t.Error(err)
			return
		}
		peer := nodelink.NewPeer(connection, "h", nil, slog.New(slog.DiscardHandler))
		link := registry.Add(chi.URLParam(request, "nodeID"), []nodelink.Capability{nodelink.CapabilityCamera}, peer)
		defer registry.Remove(link)
		_ = peer.Run(request.Context())
	})
	router.Group(func(guarded chi.Router) {
		guarded.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
				place := slices.IndexFunc(callers, func(caller identity.Caller) bool { return caller.DeviceID == request.Header.Get("Test-Device") })
				next.ServeHTTP(response, request.WithContext(identity.WithCaller(request.Context(), callers[place])))
			})
		})
		r.service.Register(humachi.New(guarded, huma.DefaultConfig("test", "1")), guarded)
	})
	served := httptest.NewServer(router)
	r.address = served.URL
	t.Cleanup(served.Close)
	t.Cleanup(func() {
		cancel()
		until.Received(t, stopped)
	})
	for _, nodeID := range []string{studio, "rack"} {
		connection, _, err := websocket.Dial(t.Context(), r.socket("/link/"+nodeID), nil)
		if err != nil {
			t.Fatal(err)
		}
		node := nodelink.NewPeer(connection, "n", map[string]nodelink.Handler{nodelink.MethodCameraList: r.list, nodelink.MethodCameraWatch: r.watch}, slog.New(slog.DiscardHandler))
		go func() { _ = node.Run(ctx) }()
		until.True(t, "the node is linked", func() bool { return slices.Contains(registry.NodeIDs(), nodeID) })
	}
	return r
}

func (r *rig) socket(path string) string { return strings.Replace(r.address, "http", "ws", 1) + path }

func (r *rig) list(context.Context, json.RawMessage, *nodelink.Stream) (any, error) {
	return nodelink.CameraList{Items: []nodelink.Camera{{ID: builtIn, Name: "Built-in"}, {ID: "pocket", Name: "Pocket", IsPhone: true}}}, nil
}

func (r *rig) watch(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
	started := &camera{t: r.t, stream: stream, context: ctx}
	if err := json.Unmarshal(body, &started.asked); err != nil {
		return nil, err
	}
	if r.refusal != "" {
		return nil, stream.Send(ctx, nodelink.CameraOutput{Ended: r.refusal})
	}
	if err := stream.Send(ctx, nodelink.CameraOutput{Accepted: true}); err != nil {
		return nil, err
	}
	r.opened <- started
	<-ctx.Done()
	return nil, ctx.Err()
}

func (c *camera) gives(output nodelink.CameraOutput) {
	c.t.Helper()
	if err := c.stream.Send(c.t.Context(), output); err != nil {
		c.t.Fatal(err)
	}
}

func (c *camera) hears() nodelink.CameraInput {
	c.t.Helper()
	ctx, cancel := context.WithTimeout(c.t.Context(), patience)
	defer cancel()
	var input nodelink.CameraInput
	if err := c.stream.Receive(ctx, &input); err != nil {
		c.t.Fatal(err)
	}
	return input
}

func (c *camera) isClosed() {
	c.t.Helper()
	select {
	case <-c.context.Done():
	case <-time.After(patience):
		c.t.Fatal("the camera is still open")
	}
}

func (r *rig) asks(caller identity.Caller, method, path string, body any, want int) []byte {
	r.t.Helper()
	encoded, err := json.Marshal(body)
	if err != nil {
		r.t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(r.t.Context(), method, r.address+path, bytes.NewReader(encoded))
	if err != nil {
		r.t.Fatal(err)
	}
	request.Header.Set("Test-Device", caller.DeviceID)
	request.Header.Set("Content-Type", "application/json")
	response, err := (&http.Client{Timeout: time.Minute}).Do(request)
	if err != nil {
		r.t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	answer, err := io.ReadAll(response.Body)
	if err != nil {
		r.t.Fatal(err)
	}
	if response.StatusCode != want {
		r.t.Fatalf("%s %s = %d %s, want %d", method, path, response.StatusCode, answer, want)
	}
	return answer
}

func wish(deviceID, cameraID string) map[string]any {
	return map[string]any{"attemptId": attempt, "deviceId": deviceID, "cameraId": cameraID, "quality": map[string]int{"longestSide": 640, "framesPerSecond": 10, "bytesPerSecond": 300_000}}
}

func (r *rig) looks() (CameraView, *camera) {
	r.t.Helper()
	shown := coretest.Decode[CameraView](r.t, r.asks(phone, http.MethodPost, "/camera-views", wish(studio, builtIn), http.StatusCreated))
	return shown, until.Received(r.t, r.opened)
}

func (r *rig) dial(caller identity.Caller, viewID string) (*websocket.Conn, int) {
	r.t.Helper()
	before := r.screenOf(viewID)
	connection, response, err := websocket.Dial(r.t.Context(), r.socket("/camera-views/"+viewID+"/stream"), &websocket.DialOptions{HTTPHeader: http.Header{"Test-Device": []string{caller.DeviceID}}})
	if response == nil {
		r.t.Fatal(err)
	}
	if err != nil {
		return nil, response.StatusCode
	}
	r.t.Cleanup(func() { _ = connection.CloseNow() })
	until.True(r.t, "the viewer is there", func() bool { return r.screenOf(viewID) != before })
	return connection, response.StatusCode
}

func (r *rig) screenOf(viewID string) *screen {
	r.service.mutex.Lock()
	shown := r.service.views[viewID]
	r.service.mutex.Unlock()
	if shown == nil {
		return nil
	}
	shown.mutex.Lock()
	defer shown.mutex.Unlock()
	return shown.screen
}

func (r *rig) read(connection *websocket.Conn) (string, error) {
	ctx, cancel := context.WithTimeout(r.t.Context(), patience)
	defer cancel()
	_, data, err := connection.Read(ctx)
	return string(data), err
}

func (r *rig) wantEnd(connection *websocket.Conn, status websocket.StatusCode, reason nodelink.CameraEnd) {
	r.t.Helper()
	text, err := r.read(connection)
	if closed, isClosed := errAsClose(err); !isClosed || closed.Code != status || reason != "" && closed.Reason != string(reason) {
		r.t.Fatalf("received %q, %v, want the end %d %s", text, err, status, reason)
	}
}

func (r *rig) wantAudit(want ...string) {
	r.t.Helper()
	recorded := func() (written []string) {
		for _, entry := range r.fixture.Audit.Entries() {
			written = append(written, entry.Action+" "+entry.Target+" "+string(entry.Outcome))
		}
		return written
	}
	until.True(r.t, "the audit log is written", func() bool { return len(recorded()) >= len(want) })
	if got := recorded(); !slices.Equal(got, want) {
		r.t.Fatalf("audit = %q, want %q", got, want)
	}
}
