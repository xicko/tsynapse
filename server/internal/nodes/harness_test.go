package nodes

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const patience = time.Minute

var (
	laptop = identity.Caller{Login: "me@example.com", DeviceID: "nLAPTOP1CNTRL", DeviceName: "laptop.example.ts.net"}
	server = identity.Caller{Login: "me@example.com", DeviceID: "nSERVER2CNTRL", DeviceName: "server.example.ts.net"}
)

type logBuffer struct {
	mutex sync.Mutex
	text  bytes.Buffer
}

func (b *logBuffer) Write(line []byte) (int, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.text.Write(line)
}

func (b *logBuffer) String() string {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.text.String()
}

type testPhones []string

func (p *testPhones) IsTestPhone(_ context.Context, deviceID string) (bool, error) {
	return slices.Contains(*p, deviceID), nil
}

type harness struct {
	t        *testing.T
	fixture  *coretest.Fixture
	logs     *logBuffer
	service  *Service
	registry *nodelink.Registry
	modules  []core.LinkModule
	phones   testPhones
	url      string
	client   *http.Client
	callers  sync.Map
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{t: t, fixture: coretest.New(databasetest.New(t)), logs: &logBuffer{}}
	h.fixture.Dependencies.Logger = slog.New(slog.NewTextHandler(h.logs, nil))
	h.restart()
	return h
}

func (h *harness) restart() {
	h.t.Helper()
	h.registry = nodelink.NewRegistry()
	h.service = New(h.fixture.Dependencies, h.registry, h.modules)
	h.service.UseTestPhones(&h.phones)
	router := chi.NewRouter()
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			if caller, known := h.callers.Load(request.Header.Get("Test-Caller")); known {
				request = request.WithContext(identity.WithCaller(request.Context(), caller.(identity.Caller)))
			}
			next.ServeHTTP(response, request)
		})
	})
	h.service.Register(humachi.New(router, huma.DefaultConfig("test", "1")), router)
	running := httptest.NewServer(router)
	h.t.Cleanup(running.Close)
	h.url, h.client = running.URL, running.Client()
}

func (h *harness) trust(pairs string) {
	h.t.Helper()
	trusted := config.TrustedNodes{}
	if pairs != "" {
		if err := trusted.UnmarshalText([]byte(pairs)); err != nil {
			h.t.Fatal(err)
		}
	}
	h.fixture.Dependencies.Config.TrustedNodes = trusted
	h.restart()
}

func (h *harness) run() {
	h.t.Helper()
	if err := h.service.Run(h.t.Context()); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) execute(statement string) {
	h.t.Helper()
	if _, err := h.fixture.Dependencies.Database.Exec(h.t.Context(), statement); err != nil {
		h.t.Fatal(err)
	}
}

type testNode struct {
	h      *harness
	peer   *nodelink.Peer
	unlink func()
}

func (h *harness) dial(caller identity.Caller) *testNode {
	h.t.Helper()
	return h.dialWith(caller, nil)
}

func (h *harness) dialWith(caller identity.Caller, handlers map[string]nodelink.Handler) *testNode {
	h.t.Helper()
	h.callers.Store(caller.DeviceID, caller)
	connection, _, err := websocket.Dial(h.t.Context(), h.url+"/nodes/link", &websocket.DialOptions{
		HTTPHeader: http.Header{"Test-Caller": {caller.DeviceID}},
	})
	if err != nil {
		h.t.Fatal(err)
	}
	peer := nodelink.NewPeer(connection, "n", handlers, slog.New(slog.DiscardHandler))
	ctx, cancel := context.WithCancel(h.t.Context())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_ = peer.Run(ctx)
	}()
	node := &testNode{h: h, peer: peer, unlink: func() {
		cancel()
		<-finished
	}}
	h.t.Cleanup(node.unlink)
	return node
}

func (n *testNode) greet(capabilities ...nodelink.Capability) error {
	hello := nodelink.Hello{Version: "1.2.3", OS: "linux", Arch: "arm64", Capabilities: capabilities}
	return n.peer.Call(n.h.t.Context(), nodelink.MethodHello, hello, nil)
}

func (h *harness) link(caller identity.Caller, capabilities ...nodelink.Capability) *testNode {
	h.t.Helper()
	node := h.dial(caller)
	if err := node.greet(capabilities...); err != nil {
		h.t.Fatal(err)
	}
	return node
}

func (h *harness) list() []Node {
	h.t.Helper()
	request, err := http.NewRequestWithContext(h.t.Context(), http.MethodGet, h.url+"/nodes", nil)
	if err != nil {
		h.t.Fatal(err)
	}
	response, err := h.client.Do(request)
	if err != nil {
		h.t.Fatal(err)
	}
	defer response.Body.Close()
	coretest.WantStatus(h.t, response.StatusCode, http.StatusOK)
	content, err := io.ReadAll(response.Body)
	if err != nil {
		h.t.Fatal(err)
	}
	if items := coretest.Decode[NodeList](h.t, content).Items; items != nil {
		return items
	}
	h.t.Fatalf("the list has no items: %s", content)
	return nil
}

func (h *harness) node(caller identity.Caller) Node {
	h.t.Helper()
	for _, node := range h.list() {
		if node.ID == caller.DeviceID {
			return node
		}
	}
	h.t.Fatalf("%s is not listed", caller.DeviceName)
	return Node{}
}

func (h *harness) eventually(what string, reached func() bool) {
	h.t.Helper()
	for deadline := time.Now().Add(patience); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if reached() {
			return
		}
	}
	h.t.Fatalf("never happened: %s", what)
}
