package terminals

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/coder/websocket"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	nodeID       = "node-1"
	loginHeader  = "Test-Login"
	deviceHeader = "Test-Device"
	me           = "me@example.com"
	stranger     = "you@example.com"
	nobody       = "nobody"
)

var patience = until.Patience()

type rig struct {
	t        *testing.T
	fixture  *coretest.Fixture
	registry *nodelink.Registry
	service  *Service
	address  string
	client   *http.Client
	shells   chan *shell
	node     *linkedNode
	device   string
	key      string
	sockets  atomic.Int64
}

type linkedNode struct {
	*websocket.Conn
	peer *nodelink.Peer
}

func newRig(t *testing.T) *rig {
	t.Helper()
	built := &rig{t: t, shells: make(chan *shell, 16)}
	built.build(map[string]nodelink.Handler{nodelink.MethodTerminalOpen: built.serveShell})
	return built
}

func (r *rig) build(handlers map[string]nodelink.Handler) {
	r.t.Helper()
	r.fixture = coretest.New(databasetest.New(r.t))
	r.startHub()
	r.linkNode(handlers)
}

func (r *rig) startHub() {
	r.t.Helper()
	r.registry = nodelink.NewRegistry()
	r.fixture.Dependencies.Nodes = r.registry
	registry, service := r.registry, New(r.fixture.Dependencies)
	r.service = service
	r.t.Cleanup(service.leave)

	router := chi.NewRouter()
	router.Get("/link/{nodeId}", func(response http.ResponseWriter, request *http.Request) {
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			r.t.Error(err)
			return
		}
		linked := chi.URLParam(request, "nodeId")
		peer := nodelink.NewPeer(connection, "h", service.LinkHandlers(linked), slog.New(slog.DiscardHandler))
		link := registry.Add(linked, []nodelink.Capability{nodelink.CapabilityTerminal, nodelink.CapabilityADB}, peer)
		defer registry.Remove(link)
		_ = peer.Run(request.Context())
	})
	router.Group(func(guarded chi.Router) {
		guarded.Use(identify, r.countSockets)
		service.Register(humachi.New(guarded, huma.DefaultConfig("test", "1")), guarded)
	})
	server := httptest.NewServer(router)
	r.t.Cleanup(server.Close)
	r.address, r.client = server.URL, server.Client()
}

func (r *rig) run(alone, ping, silence time.Duration) (stop func()) {
	r.t.Helper()
	service := r.service
	service.limits = limits{
		alone:   alone,
		ended:   alone,
		sweep:   50 * time.Millisecond,
		retry:   50 * time.Millisecond,
		catchUp: patience,
		ping:    ping,
		silence: silence,
	}
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_ = service.Run(ctx)
	}()
	stop = func() {
		cancel()
		until.Received(r.t, finished)
	}
	r.t.Cleanup(stop)
	return stop
}

func (r *rig) linkNode(handlers map[string]nodelink.Handler) {
	r.t.Helper()
	r.node = r.linkAs(nodeID, handlers)
}

func (r *rig) linkAs(id string, handlers map[string]nodelink.Handler) *linkedNode {
	r.t.Helper()
	connection, _, err := websocket.Dial(r.t.Context(), r.socket("/link/"+id), nil)
	if err != nil {
		r.t.Fatal(err)
	}
	linked := &linkedNode{Conn: connection, peer: nodelink.NewPeer(connection, "n", handlers, slog.New(slog.DiscardHandler))}
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_ = linked.peer.Run(ctx)
	}()
	r.t.Cleanup(func() {
		cancel()
		until.Received(r.t, finished)
	})
	registry := r.registry
	until.True(r.t, "the node is linked", func() bool {
		return slices.Contains(registry.WithCapability(nodelink.CapabilityTerminal), id)
	})
	return linked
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

func (r *rig) countSockets(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if strings.HasSuffix(request.URL.Path, "/stream") {
			r.sockets.Add(1)
			defer r.sockets.Add(-1)
		}
		next.ServeHTTP(response, request)
	})
}

func (r *rig) socket(path string) string {
	return strings.Replace(r.address, "http", "ws", 1) + path
}

func (r *rig) call(ctx context.Context, login, method, path string, body any) (int, http.Header, []byte, error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return 0, nil, nil, err
	}
	request, err := http.NewRequestWithContext(ctx, method, r.address+path, bytes.NewReader(encoded))
	if err != nil {
		return 0, nil, nil, err
	}
	request.Header.Set(loginHeader, login)
	request.Header.Set(deviceHeader, r.device)
	request.Header.Set("Content-Type", "application/json")
	if r.key != "" {
		request.Header.Set("Idempotency-Key", r.key)
	}
	response, err := r.client.Do(request)
	if err != nil {
		return 0, nil, nil, err
	}
	defer func() { _ = response.Body.Close() }()
	answer, err := io.ReadAll(response.Body)
	return response.StatusCode, response.Header, answer, err
}

func (r *rig) request(login, method, path string, body any, want int) []byte {
	r.t.Helper()
	status, _, answer, err := r.call(r.t.Context(), login, method, path, body)
	if err != nil {
		r.t.Fatal(err)
	}
	if status != want {
		r.t.Fatalf("%s %s = %d %s, want %d", method, path, status, answer, want)
	}
	return answer
}

func (r *rig) open() (Terminal, *shell) {
	r.t.Helper()
	answer := r.request(me, http.MethodPost, "/terminals", map[string]any{"nodeId": nodeID}, http.StatusCreated)
	return coretest.Decode[Terminal](r.t, answer), until.Received(r.t, r.shells)
}

func (r *rig) list(login string) []string {
	r.t.Helper()
	answer := r.request(login, http.MethodGet, "/terminals", nil, http.StatusOK)
	ids := []string{}
	for _, item := range coretest.Decode[TerminalList](r.t, answer).Items {
		ids = append(ids, item.ID)
	}
	return ids
}

func (r *rig) dial(login, id string) (*client, int, error) {
	return r.dialWith(login, id, "")
}

func (r *rig) dialWith(login, id, query string) (*client, int, error) {
	connection, response, err := websocket.Dial(r.t.Context(), r.socket("/terminals/"+id+"/stream"+query), &websocket.DialOptions{
		HTTPHeader: http.Header{loginHeader: []string{login}, deviceHeader: []string{r.device}},
	})
	if err != nil {
		if response == nil {
			return nil, 0, err
		}
		return nil, response.StatusCode, err
	}
	connection.SetReadLimit(1 << 20)
	r.t.Cleanup(func() { _ = connection.CloseNow() })
	return &client{t: r.t, connection: connection}, response.StatusCode, nil
}

func (r *rig) join(id string) *client {
	r.t.Helper()
	joined, _, err := r.dial(me, id)
	if err != nil {
		r.t.Fatal(err)
	}
	return joined
}

func (r *rig) waitUntilAlone(id string) {
	r.t.Helper()
	found, err := r.service.find(r.t.Context(), me, id)
	if err != nil {
		r.t.Fatal(err)
	}
	until.True(r.t, "a socket came and went", func() bool {
		found.mutex.Lock()
		defer found.mutex.Unlock()
		return found.leftAt.After(found.terminal.CreatedAt) && found.viewer == nil
	})
}

func (r *rig) waitUntilReceived(id string, count int) {
	r.t.Helper()
	found, err := r.service.find(r.t.Context(), me, id)
	if err != nil {
		r.t.Fatal(err)
	}
	until.True(r.t, fmt.Sprintf("the hub received %d bytes", count), func() bool {
		found.mutex.Lock()
		defer found.mutex.Unlock()
		return found.output.End() == int64(count)
	})
}

func (r *rig) wantAudit(want ...coretest.AuditEntry) {
	r.t.Helper()
	until.True(r.t, fmt.Sprintf("the audit log has %d entries", len(want)), func() bool {
		return len(r.fixture.Audit.Entries()) >= len(want)
	})
	if got := r.fixture.Audit.Entries(); !slices.Equal(got, want) {
		r.t.Fatalf("the audit log is %v, want %v", got, want)
	}
}

func audited(action string, outcome core.Outcome) coretest.AuditEntry {
	return coretest.AuditEntry{Action: action, Target: nodeID, Outcome: outcome}
}

type client struct {
	t          *testing.T
	connection *websocket.Conn
	shown      bytes.Buffer

	reports bool
}

func (c *client) read() (websocket.MessageType, []byte, error) {
	ctx, cancel := context.WithTimeout(c.t.Context(), patience)
	defer cancel()
	return c.connection.Read(ctx)
}

func (c *client) waitForBytes(count int) string {
	c.t.Helper()
	silentSince := time.Now()
	for c.shown.Len() < count {
		kind, message, err := c.read()
		if err != nil || kind != websocket.MessageBinary {
			c.t.Fatalf("after %d of %d bytes: %v %q, %v", c.shown.Len(), count, kind, message, err)
		}
		if len(message) > 0 {
			silentSince = time.Now()
		} else if time.Since(silentSince) > patience {
			c.t.Fatalf("nothing was shown for %s after %q", patience, c.shown.String())
		}
		c.shown.Write(message)
		if c.reports && len(message) > 0 {
			c.acknowledge(len(message))
		}
	}
	return c.shown.String()
}

func (c *client) waitFor(text string) {
	c.t.Helper()
	for !strings.Contains(c.shown.String(), text) {
		c.waitForBytes(c.shown.Len() + 1)
	}
}

func (c *client) finish() (notice string, err error) {
	c.t.Helper()
	for {
		kind, message, err := c.read()
		if errors.Is(err, context.DeadlineExceeded) {
			c.t.Fatal("the socket never closed")
		}
		if err != nil {
			return notice, err
		}
		if kind == websocket.MessageText {
			notice += string(message)
			continue
		}
		c.shown.Write(message)
	}
}

func (c *client) wantClosed(status websocket.StatusCode) {
	c.t.Helper()
	if _, err := c.finish(); websocket.CloseStatus(err) != status {
		c.t.Fatalf("the socket closed with %v, want status %d", err, status)
	}
}

func (c *client) wantExit(code int) {
	c.t.Helper()
	notice, err := c.finish()
	if notice != fmt.Sprintf(`{"exitCode":%d}`, code) || websocket.CloseStatus(err) != websocket.StatusNormalClosure {
		c.t.Fatalf("the terminal ended with %q and %v, want exit code %d and a normal close", notice, err, code)
	}
}

func (c *client) send(kind websocket.MessageType, message string) {
	c.t.Helper()
	if err := c.connection.Write(c.t.Context(), kind, []byte(message)); err != nil {
		c.t.Fatal(err)
	}
}

func (c *client) drop() {
	_ = c.connection.CloseNow()
}

func numbered(size int) func(int) string {
	return func(index int) string {
		line := fmt.Sprintf("%08d ", index)
		return strings.Repeat(line, size/len(line)+1)[:size]
	}
}
