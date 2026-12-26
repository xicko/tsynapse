package screens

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
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	patience     = time.Minute
	nodeID       = "computer"
	phoneID      = "phone"
	phoneSerial  = "100.64.0.7:5555"
	loginHeader  = "Test-Login"
	deviceHeader = "Test-Device"
	me           = "me@example.com"
	stranger     = "you@example.com"
	nobody       = "nobody"
)

type rig struct {
	t       *testing.T
	fixture *coretest.Fixture
	service *Service
	address string
	client  *http.Client
	shown   chan *shownPhone
	device  string
}

type shownPhone struct {
	t       *testing.T
	request nodelink.ScreenOpen
	stream  *nodelink.Stream
	context context.Context
	end     chan error
}

func newRig(t *testing.T) *rig {
	t.Helper()
	built := &rig{t: t, shown: make(chan *shownPhone, 8)}
	return built.build(map[string]nodelink.Handler{nodelink.MethodADBScreen: built.serve})
}

func (r *rig) build(handlers map[string]nodelink.Handler) *rig {
	r.t.Helper()
	registry := nodelink.NewRegistry()
	r.fixture = coretest.New(nil)
	r.fixture.Dependencies.Nodes = registry
	r.fixture.Phones.Ready = core.LivePhone{NodeID: nodeID, Serial: phoneSerial}
	r.fixture.Devices.Items = []core.Device{{ID: nodeID, Name: "Studio"}}
	r.service = New(r.fixture.Dependencies)
	r.service.limits = limits{unseen: patience, left: 300 * time.Millisecond, ping: patience, silence: patience}
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		_ = r.service.Run(ctx)
	}()

	router := chi.NewRouter()
	router.Get("/link", func(response http.ResponseWriter, request *http.Request) {
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			r.t.Error(err)
			return
		}
		peer := nodelink.NewPeer(connection, "h", nil, slog.New(slog.DiscardHandler))
		link := registry.Add(nodeID, []nodelink.Capability{nodelink.CapabilityADB}, peer)
		defer registry.Remove(link)
		_ = peer.Run(request.Context())
	})
	router.Group(func(guarded chi.Router) {
		guarded.Use(identify)
		r.service.Register(humachi.New(guarded, huma.DefaultConfig("test", "1")), guarded)
	})
	server := httptest.NewServer(router)
	r.address, r.client = server.URL, server.Client()
	r.t.Cleanup(server.Close)
	r.t.Cleanup(func() {
		cancel()
		<-stopped
	})
	connection, _, err := websocket.Dial(r.t.Context(), r.socket("/link"), nil)
	if err != nil {
		r.t.Fatal(err)
	}
	node := nodelink.NewPeer(connection, "n", handlers, slog.New(slog.DiscardHandler))
	go func() { _ = node.Run(ctx) }()
	eventually(r.t, "the node is linked", func() bool {
		return slices.Contains(registry.WithCapability(nodelink.CapabilityADB), nodeID)
	})
	return r
}

func identify(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		caller := identity.Caller{Login: request.Header.Get(loginHeader), DeviceID: request.Header.Get(deviceHeader)}
		if caller.Login == nobody {
			caller = identity.Caller{DeviceID: "server", Tags: []string{"tag:server"}}
		}
		next.ServeHTTP(response, request.WithContext(identity.WithCaller(request.Context(), caller)))
	})
}

func (r *rig) serve(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
	started := &shownPhone{t: r.t, stream: stream, context: ctx, end: make(chan error, 1)}
	if err := json.Unmarshal(body, &started.request); err != nil {
		return nil, err
	}
	if started.request.Quality.LongestSide == 160 {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "adb could not connect: Connection refused")
	}
	if err := stream.Send(ctx, nodelink.ScreenOutput{Accepted: true}); err != nil {
		return nil, err
	}
	r.shown <- started
	select {
	case err := <-started.end:
		return nil, err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (p *shownPhone) send(output nodelink.ScreenOutput) {
	p.t.Helper()
	if err := p.stream.Send(p.t.Context(), output); err != nil {
		p.t.Fatal(err)
	}
}

func (p *shownPhone) hears() nodelink.ScreenInput {
	p.t.Helper()
	ctx, cancel := context.WithTimeout(p.t.Context(), patience)
	defer cancel()
	var input nodelink.ScreenInput
	if err := p.stream.Receive(ctx, &input); err != nil {
		p.t.Fatal(err)
	}
	return input
}

func (p *shownPhone) isLeft() {
	p.t.Helper()
	select {
	case <-p.context.Done():
	case <-time.After(patience):
		p.t.Fatal("the node still shows the screen")
	}
}

func (r *rig) request(login, method, path string, body any, want int) []byte {
	r.t.Helper()
	encoded, err := json.Marshal(body)
	if err != nil {
		r.t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(r.t.Context(), method, r.address+path, bytes.NewReader(encoded))
	if err != nil {
		r.t.Fatal(err)
	}
	request.Header.Set(loginHeader, login)
	request.Header.Set(deviceHeader, r.device)
	request.Header.Set("Content-Type", "application/json")
	response, err := r.client.Do(request)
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

func wish(longestSide int) map[string]any {
	return map[string]any{
		"deviceId": phoneID,
		"quality":  map[string]int{"longestSide": longestSide, "bitRate": 4_000_000, "framesPerSecond": 60},
	}
}

func (r *rig) open() (Screen, *shownPhone) {
	r.t.Helper()
	opened := coretest.Decode[Screen](r.t, r.request(me, http.MethodPost, "/screens", wish(1280), http.StatusCreated))
	return opened, <-r.shown
}

func (r *rig) socket(path string) string {
	return strings.Replace(r.address, "http", "ws", 1) + path
}

type client struct {
	t          *testing.T
	connection *websocket.Conn
}

func (r *rig) dial(login, id string) (*client, int) {
	r.t.Helper()
	connection, response, err := websocket.Dial(r.t.Context(), r.socket("/screens/"+id+"/stream"), &websocket.DialOptions{
		HTTPHeader: http.Header{loginHeader: []string{login}, deviceHeader: []string{r.device}},
	})
	if response == nil {
		r.t.Fatal(err)
	}
	if err != nil {
		return nil, response.StatusCode
	}
	connection.SetReadLimit(4 << 20)
	r.t.Cleanup(func() { _ = connection.CloseNow() })
	return &client{t: r.t, connection: connection}, response.StatusCode
}

func (r *rig) join(id string) *client {
	r.t.Helper()
	joined, status := r.dial(me, id)
	if joined == nil {
		r.t.Fatalf("join = %d", status)
	}
	return joined
}

func (c *client) receive() (websocket.MessageType, string) {
	c.t.Helper()
	ctx, cancel := context.WithTimeout(c.t.Context(), patience)
	defer cancel()
	kind, data, err := c.connection.Read(ctx)
	if err != nil {
		c.t.Fatal(err)
	}
	return kind, string(data)
}

func (c *client) sees(want string) {
	c.t.Helper()
	if kind, got := c.receive(); kind != websocket.MessageBinary || got != want {
		c.t.Fatalf("received %v %q, want the packet %q", kind, got, want)
	}
}

func (c *client) closedWith() websocket.StatusCode {
	c.t.Helper()
	ctx, cancel := context.WithTimeout(c.t.Context(), patience)
	defer cancel()
	_, data, err := c.connection.Read(ctx)
	if err == nil {
		c.t.Fatalf("received %q, want the end", data)
	}
	return websocket.CloseStatus(err)
}

func (c *client) send(kind websocket.MessageType, data string) {
	c.t.Helper()
	if err := c.connection.Write(c.t.Context(), kind, []byte(data)); err != nil {
		c.t.Fatal(err)
	}
}

func (r *rig) wantAudit(want ...string) {
	r.t.Helper()
	entries := func() []string {
		var written []string
		for _, entry := range r.fixture.Audit.Entries() {
			written = append(written, entry.Action+" "+entry.Target+" "+string(entry.Outcome))
		}
		return written
	}
	eventually(r.t, "the audit log is written", func() bool { return len(entries()) >= len(want) })
	if got := entries(); !slices.Equal(got, want) {
		r.t.Fatalf("audit = %q, want %q", got, want)
	}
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
