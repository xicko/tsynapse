package news

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/coder/websocket"
)

type cable struct {
	net.Conn
	cut *atomic.Bool
}

func (c cable) Write(content []byte) (int, error) {
	if c.cut.Load() {
		return len(content), nil
	}
	return c.Conn.Write(content)
}

type socket chan net.Conn

func (s socket) Accept() (net.Conn, error) {
	if connection, open := <-s; open {
		return connection, nil
	}
	return nil, net.ErrClosed
}

func (s socket) Close() error   { return nil }
func (s socket) Addr() net.Addr { return &net.UnixAddr{} }

func linkToAHub(t *testing.T, cut *atomic.Bool) *websocket.Conn {
	t.Helper()
	near, far := net.Pipe()
	plugged := make(socket, 1)
	plugged <- far
	close(plugged)
	hub := http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			t.Error(err)
			return
		}
		<-connection.CloseRead(context.WithoutCancel(request.Context())).Done()
	})
	server := &http.Server{Handler: hub}
	go func() { _ = server.Serve(plugged) }()
	client := &http.Client{Transport: &http.Transport{
		DialContext:       func(context.Context, string, string) (net.Conn, error) { return cable{near, cut}, nil },
		DisableKeepAlives: true,
	}}
	connection, response, err := websocket.Dial(t.Context(), "ws://hub.test", &websocket.DialOptions{HTTPClient: client})
	if err != nil {
		t.Fatal(err)
	}
	if response.Body != nil {
		_ = response.Body.Close()
	}
	return connection
}

func TestAHubThatNoLongerAnswersIsLeft(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		var cut atomic.Bool
		connection := linkToAHub(t, &cut)
		nothing := func(context.Context, []topic) ([]piece, []topic) { return nil, nil }
		watcher := &Watcher{desk: newDesk(nothing, func(Message) error { return nil }), presence: nobodyIsHere(), readings: nothingWasRead(), received: newReceived(nil, slog.New(slog.DiscardHandler))}
		const quiet = 8 * time.Hour
		started := time.Now()
		time.AfterFunc(quiet, func() { cut.Store(true) })
		ctx, cancel := context.WithTimeout(t.Context(), 24*time.Hour)
		defer cancel()
		err := watcher.stay(ctx, connection)
		if ctx.Err() != nil {
			t.Fatal("the watcher waits for a hub that is gone")
		}
		if lasted := time.Since(started); lasted < quiet || lasted > quiet+pingInterval+pingTimeout {
			t.Fatalf("the link lasted %v and ended with %v", lasted, err)
		}
	})
}
