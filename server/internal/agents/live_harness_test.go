package agents

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/coder/websocket"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/livetext"
	"github.com/xicko/tsynapse/server/internal/livetext/livetexttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type linkedNodes struct {
	answeringNodes
	registry *nodelink.Registry
}

func (n linkedNodes) Open(ctx context.Context, nodeID, method string, parameters any) (*nodelink.Stream, error) {
	return n.registry.Open(ctx, nodeID, method, parameters)
}

type liveBench struct {
	*bench
	registry *nodelink.Registry
	address  string
	log      *strings.Builder
	board    *livetext.Board
	unlink   func()

	mutex    sync.Mutex
	watching int
	opened   int
}

func newLiveBench(t *testing.T) *liveBench {
	t.Helper()
	b := &liveBench{bench: newBench(t), registry: nodelink.NewRegistry(), log: &strings.Builder{}, board: livetext.NewBoard()}
	b.fixture.Dependencies.Nodes = linkedNodes{answeringNodes: answeringNodes{b.fixture.Nodes}, registry: b.registry}
	b.fixture.Dependencies.Logger = slog.New(slog.NewTextHandler(b.log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	b.serve()
	router := chi.NewRouter()
	router.Get("/link", b.acceptLink)
	router.Group(func(guarded chi.Router) {
		guarded.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
				if request.Header.Get("Stranger") == "" {
					request = request.WithContext(identity.WithCaller(request.Context(), phone))
				}
				next.ServeHTTP(response, request)
			})
		})
		b.service.Register(humachi.New(guarded, huma.DefaultConfig("test", "1")), guarded)
	})
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)
	t.Cleanup(b.service.live.stop)
	b.address = strings.Replace(server.URL, "http", "ws", 1)
	b.linkWith(map[string]nodelink.Handler{nodelink.MethodAgentWatch: b.watch})
	return b
}

func (b *liveBench) acceptLink(response http.ResponseWriter, request *http.Request) {
	connection, err := websocket.Accept(response, request, nil)
	if err != nil {
		b.t.Error(err)
		return
	}
	peer := nodelink.NewPeer(connection, "h", b.service.LinkHandlers(workshop), slog.New(slog.DiscardHandler))
	link := b.registry.Add(workshop, []nodelink.Capability{nodelink.CapabilityAgent}, peer)
	defer b.registry.Remove(link)
	_ = peer.Run(request.Context())
}

func (b *liveBench) linkWith(handlers map[string]nodelink.Handler) {
	b.t.Helper()
	connection, _, err := websocket.Dial(b.t.Context(), b.address+"/link", nil)
	if err != nil {
		b.t.Fatal(err)
	}
	peer := nodelink.NewPeer(connection, "n", handlers, slog.New(slog.DiscardHandler))
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_ = peer.Run(ctx)
	}()
	b.unlink = sync.OnceFunc(func() {
		cancel()
		until.Received(b.t, finished)
		until.True(b.t, "the hub notices", func() bool { return len(b.registry.NodeIDs()) == 0 })
	})
	b.t.Cleanup(cancel)
	until.True(b.t, "the node is linked", func() bool { return len(b.registry.NodeIDs()) == 1 })
	if err := peer.Call(b.t.Context(), nodelink.MethodAgentSync, nodelink.AgentSync{Instance: instance}, nil); err != nil {
		b.t.Fatal(err)
	}
}

func (b *liveBench) watch(ctx context.Context, _ json.RawMessage, stream *nodelink.Stream) (any, error) {
	b.count(1)
	defer b.count(-1)
	reader := b.board.Read(0)
	defer reader.Close()
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-reader.News():
		}
		frames, err := reader.Take(ctx)
		if err != nil {
			return nil, err
		}
		for _, frame := range frames {
			if err := stream.Send(ctx, frame); err != nil {
				return nil, err
			}
		}
	}
}

func (b *liveBench) count(step int) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.watching += step
	b.opened += max(step, 0)
}

func (b *liveBench) watches() (now, ever int) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.watching, b.opened
}

type liveSocket struct {
	*websocket.Conn
	screen *livetexttest.Screen
	closed chan error
}

func (b *liveBench) dial(sessionID string) *liveSocket {
	b.t.Helper()
	connection, response, err := websocket.Dial(b.t.Context(), b.address+"/agent-sessions/"+sessionID+"/live", nil)
	if err != nil {
		b.t.Fatal(err, response)
	}
	connection.SetReadLimit(8 << 20)
	b.t.Cleanup(func() { _ = connection.CloseNow() })
	return &liveSocket{Conn: connection, screen: livetexttest.NewScreen(), closed: make(chan error, 1)}
}

func (b *liveBench) view(sessionID string) *liveSocket {
	b.t.Helper()
	socket := b.dial(sessionID)
	socket.follow()
	b.t.Cleanup(func() {
		if err := socket.screen.Fault(); err != nil {
			b.t.Error(err)
		}
	})
	return socket
}

func (l *liveSocket) follow() {
	go func() {
		for {
			_, message, err := l.Read(context.Background())
			if err != nil {
				l.closed <- err
				return
			}
			var frame livetext.Frame
			if err := json.Unmarshal(message, &frame); err != nil {
				l.closed <- err
				return
			}
			l.screen.Show(frame)
		}
	}()
}

func (b *liveBench) reads(socket *liveSocket, text string) {
	b.t.Helper()
	until.True(b.t, "the viewer reads "+text, func() bool { return socket.screen.Text(livetext.Message) == text })
}

func (l *liveSocket) wait(t *testing.T) error {
	t.Helper()
	select {
	case err := <-l.closed:
		return err
	case <-time.After(until.Patience()):
		t.Fatal("the socket stays open")
		return nil
	}
}
