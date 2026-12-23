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
	"sync"
	"sync/atomic"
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
	patience     = 20 * time.Second
	nodeID       = "node-1"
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
	shells  chan *shell
	node    *websocket.Conn
	device  string
	sockets atomic.Int64
}

func newRig(t *testing.T) *rig {
	t.Helper()
	built := &rig{t: t, shells: make(chan *shell, 16)}
	built.build(map[string]nodelink.Handler{nodelink.MethodTerminalOpen: built.serveShell})
	return built
}

func (r *rig) build(handlers map[string]nodelink.Handler) {
	r.t.Helper()
	registry := nodelink.NewRegistry()
	r.fixture = coretest.New(nil)
	r.fixture.Dependencies.Nodes = registry
	r.service = New(r.fixture.Dependencies)

	router := chi.NewRouter()
	router.Get("/link", func(response http.ResponseWriter, request *http.Request) {
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			r.t.Error(err)
			return
		}
		peer := nodelink.NewPeer(connection, "h", nil, slog.New(slog.DiscardHandler))
		link := registry.Add(nodeID, []nodelink.Capability{nodelink.CapabilityTerminal}, peer)
		defer registry.Remove(link)
		_ = peer.Run(request.Context())
	})
	router.Group(func(guarded chi.Router) {
		guarded.Use(identify, r.countSockets)
		r.service.Register(humachi.New(guarded, huma.DefaultConfig("test", "1")), guarded)
	})
	server := httptest.NewServer(router)
	r.t.Cleanup(server.Close)
	r.address = server.URL
	r.linkNode(handlers)
	waitUntil(r.t, "the node is linked", func() bool {
		return len(registry.WithCapability(nodelink.CapabilityTerminal)) == 1
	})
}

func (r *rig) linkNode(handlers map[string]nodelink.Handler) {
	r.t.Helper()
	connection, _, err := websocket.Dial(r.t.Context(), r.socket("/link"), nil)
	if err != nil {
		r.t.Fatal(err)
	}
	r.node = connection
	peer := nodelink.NewPeer(connection, "n", handlers, slog.New(slog.DiscardHandler))
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_ = peer.Run(ctx)
	}()
	r.t.Cleanup(func() {
		cancel()
		<-finished
	})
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
	response, err := http.DefaultClient.Do(request)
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
	return coretest.Decode[Terminal](r.t, answer), <-r.shells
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
		HTTPHeader: http.Header{loginHeader: []string{login}},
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
	found, err := r.service.find(me, id)
	if err != nil {
		r.t.Fatal(err)
	}
	waitUntil(r.t, "a socket came and went", func() bool {
		found.mutex.Lock()
		defer found.mutex.Unlock()
		return found.visits > 0 && found.viewer == nil
	})
}

func (r *rig) wantAudit(want ...coretest.AuditEntry) {
	r.t.Helper()
	waitUntil(r.t, fmt.Sprintf("the audit log is %v", want), func() bool {
		return slices.Equal(r.fixture.Audit.Entries(), want)
	})
}

func audited(action string, outcome core.Outcome) coretest.AuditEntry {
	return coretest.AuditEntry{Action: action, Target: nodeID, Outcome: outcome}
}

type client struct {
	t          *testing.T
	connection *websocket.Conn
	shown      bytes.Buffer
}

func (c *client) read() (websocket.MessageType, []byte, error) {
	ctx, cancel := context.WithTimeout(c.t.Context(), patience)
	defer cancel()
	return c.connection.Read(ctx)
}

func (c *client) waitForBytes(count int) string {
	c.t.Helper()
	for c.shown.Len() < count {
		kind, message, err := c.read()
		if err != nil || kind != websocket.MessageBinary {
			c.t.Fatalf("after %d of %d bytes: %v %q, %v", c.shown.Len(), count, kind, message, err)
		}
		c.shown.Write(message)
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

type shell struct {
	request nodelink.TerminalOpen
	stream  *nodelink.Stream
	window  *nodelink.Window
	inputs  chan nodelink.TerminalInput
	closed  <-chan struct{}
	exit    chan int
	manual  bool
	mutex   sync.Mutex
}

func (r *rig) serveShell(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
	started := &shell{
		stream: stream,
		window: nodelink.NewWindow(nodelink.TerminalWindow),
		inputs: make(chan nodelink.TerminalInput, 4096),
		closed: ctx.Done(),
		exit:   make(chan int, 1),
	}
	if err := json.Unmarshal(body, &started.request); err != nil {
		return nil, err
	}
	switch started.request.Directory {
	case "/missing":
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the directory does not exist on this computer")
	case "/slow":
		r.shells <- started
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if err := stream.Send(context.Background(), nodelink.TerminalOutput{}); err != nil {
		return nil, err
	}
	r.shells <- started
	go started.listen(ctx)
	select {
	case code := <-started.exit:
		return nodelink.TerminalExit{ExitCode: code}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (s *shell) listen(ctx context.Context) {
	for {
		var input nodelink.TerminalInput
		if s.stream.Receive(ctx, &input) != nil {
			return
		}
		s.window.Release(input.Acknowledged)
		if len(input.Data) == 0 && input.Columns == 0 {
			continue
		}
		s.inputs <- input
		if !s.acknowledgesByHand() {
			_ = s.stream.Send(context.Background(), nodelink.TerminalOutput{Acknowledged: 1})
		}
	}
}

func (s *shell) acknowledgeByHand() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.manual = true
}

func (s *shell) acknowledgesByHand() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.manual
}

func (s *shell) print(ctx context.Context, output string) error {
	if err := s.window.Acquire(ctx); err != nil {
		return err
	}
	return s.stream.Send(context.Background(), nodelink.TerminalOutput{Data: []byte(output)})
}

func (s *shell) mustPrint(t *testing.T, output string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), patience)
	defer cancel()
	if err := s.print(ctx, output); err != nil {
		t.Fatalf("print %d bytes: %v", len(output), err)
	}
}

func (s *shell) printUntilBlocked(t *testing.T, part func(int) string) string {
	t.Helper()
	var printed strings.Builder
	for index := 0; ; index++ {
		ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
		output := part(index)
		err := s.print(ctx, output)
		cancel()
		if errors.Is(err, context.DeadlineExceeded) {
			return printed.String()
		}
		if err != nil {
			t.Fatal(err)
		}
		printed.WriteString(output)
		if printed.Len() > 64<<20 {
			t.Fatal("the shell was never slowed down")
		}
	}
}

func (s *shell) input(t *testing.T) nodelink.TerminalInput {
	t.Helper()
	select {
	case input := <-s.inputs:
		return input
	case <-time.After(patience):
		t.Fatal("no input arrived")
		return nodelink.TerminalInput{}
	}
}

func (s *shell) wantClosed(t *testing.T) {
	t.Helper()
	select {
	case <-s.closed:
	case <-time.After(patience):
		t.Fatal("the shell was not closed")
	}
}

func (s *shell) wantOpen(t *testing.T) {
	t.Helper()
	select {
	case <-s.closed:
		t.Fatal("the shell was closed")
	default:
	}
}

func numbered(size int) func(int) string {
	return func(index int) string {
		line := fmt.Sprintf("%08d ", index)
		return strings.Repeat(line, size/len(line)+1)[:size]
	}
}

func waitUntil(t *testing.T, what string, reached func() bool) {
	t.Helper()
	for deadline := time.Now().Add(patience); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if reached() {
			return
		}
	}
	t.Fatalf("it never happened that %s", what)
}
