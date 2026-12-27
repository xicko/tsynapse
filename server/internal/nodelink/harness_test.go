package nodelink

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/until"
)

var patience = until.Patience()

type client struct {
	t          *testing.T
	connection *websocket.Conn
	wire       *wire
	peer       *Peer
	ended      chan error
}

func serveClient(handlers map[string]Handler, clock func() time.Time, peers chan<- *Peer, ended chan<- error) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			ended <- err
			return
		}
		peer := NewPeer(connection, "h", handlers, slog.New(slog.DiscardHandler))
		peer.clock = clock
		peers <- peer
		ended <- peer.Run(request.Context())
	})
}

func connectClient(t *testing.T, handlers map[string]Handler) *client {
	t.Helper()
	peers, ended := make(chan *Peer, 1), make(chan error, 1)
	server := httptest.NewServer(serveClient(handlers, time.Now, peers, ended))
	t.Cleanup(server.Close)
	connection, _, err := websocket.Dial(t.Context(), strings.Replace(server.URL, "http", "ws", 1), nil)
	if err != nil {
		t.Fatal(err)
	}
	connection.SetReadLimit(readLimit)
	t.Cleanup(func() { _ = connection.CloseNow() })
	return &client{t: t, connection: connection, peer: until.Received(t, peers), ended: ended}
}

type wire struct {
	net.Conn
	cut    atomic.Bool
	pace   atomic.Int64
	buffer chan []byte
	closed chan struct{}
	once   sync.Once
}

func newWire(connection net.Conn, buffered int) *wire {
	made := &wire{Conn: connection, buffer: make(chan []byte, buffered), closed: make(chan struct{})}
	if buffered > 0 {
		go made.forward()
	}
	return made
}

func (w *wire) forward() {
	for {
		select {
		case data := <-w.buffer:
			w.linger(len(data))
			if _, err := w.Conn.Write(data); err != nil {
				return
			}
		case <-w.closed:
			return
		}
	}
}

func (w *wire) linger(size int) {
	bytesPerSecond := w.pace.Load()
	if bytesPerSecond == 0 {
		return
	}
	select {
	case <-w.closed:
	case <-time.After(time.Duration(size) * time.Second / time.Duration(bytesPerSecond)):
	}
}

func (w *wire) Write(data []byte) (int, error) {
	if w.cut.Load() {
		return 0, errors.New("the wire was cut")
	}
	if cap(w.buffer) == 0 {
		return w.Conn.Write(data)
	}
	select {
	case w.buffer <- slices.Clone(data):
		return len(data), nil
	case <-w.closed:
		return 0, net.ErrClosed
	}
}

func (w *wire) Close() error {
	w.once.Do(func() { close(w.closed) })
	return w.Conn.Close()
}

type pipes struct {
	accepted chan net.Conn
	closed   chan struct{}
	wires    chan *wire
	buffered int
}

func (p pipes) Accept() (net.Conn, error) {
	select {
	case connection := <-p.accepted:
		return connection, nil
	case <-p.closed:
		return nil, net.ErrClosed
	}
}

func (p pipes) Close() error {
	close(p.closed)
	return nil
}

func (p pipes) Addr() net.Addr {
	return &net.UnixAddr{Name: "pipes"}
}

func (p pipes) dial(context.Context, string, string) (net.Conn, error) {
	near, far := net.Pipe()
	hubSide := newWire(far, p.buffered)
	p.accepted <- hubSide
	p.wires <- hubSide
	return newWire(near, p.buffered), nil
}

func withoutBuffers(t *testing.T, handlers map[string]Handler, use func(t *testing.T, client *client)) {
	t.Helper()
	withBuffers(t, 0, handlers, use)
}

func withBuffers(t *testing.T, buffered int, handlers map[string]Handler, use func(t *testing.T, client *client)) {
	t.Helper()
	withClock(t, time.Now, buffered, handlers, use)
}

func withClock(t *testing.T, clock func() time.Time, buffered int, handlers map[string]Handler, use func(t *testing.T, client *client)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		peers, ended := make(chan *Peer, 1), make(chan error, 1)
		listener := pipes{accepted: make(chan net.Conn), closed: make(chan struct{}), wires: make(chan *wire, 1), buffered: buffered}
		server := &http.Server{Handler: serveClient(handlers, clock, peers, ended), ReadHeaderTimeout: time.Minute}
		served := make(chan struct{})
		go func() {
			defer close(served)
			_ = server.Serve(listener)
		}()
		defer func() {
			_ = server.Close()
			<-served
		}()
		connection, _, err := websocket.Dial(t.Context(), "ws://hub/", &websocket.DialOptions{
			HTTPClient: &http.Client{Transport: &http.Transport{DialContext: listener.dial}},
		})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = connection.CloseNow() }()
		connection.SetReadLimit(readLimit)
		use(t, &client{t: t, connection: connection, wire: <-listener.wires, peer: <-peers, ended: ended})
	})
}

func (c *client) join(handlers map[string]Handler) *Peer {
	node := NewPeer(c.connection, "n", handlers, slog.New(slog.DiscardHandler))
	go func() { _ = node.Run(c.t.Context()) }()
	return node
}

func (c *client) write(message frame) error {
	encoded, err := json.Marshal(message)
	if err != nil {
		return err
	}
	return c.connection.Write(c.t.Context(), websocket.MessageText, encoded)
}

func (c *client) send(message frame) {
	c.t.Helper()
	if err := c.write(message); err != nil {
		c.t.Fatal(err)
	}
}

func (c *client) request(number int, method string, body json.RawMessage) {
	c.t.Helper()
	message := []byte(`{"kind":"request","id":"n` + strconv.Itoa(number) + `","method":"` + method + `"`)
	if body != nil {
		message = append(append(message, `,"body":`...), body...)
	}
	if err := c.connection.Write(c.t.Context(), websocket.MessageText, append(message, '}')); err != nil {
		c.t.Fatal(err)
	}
}

func (c *client) sendRepeated(start string, large json.RawMessage) {
	c.t.Helper()
	message := start + `,"body":` + string(large) + `,"body":1}`
	if err := c.connection.Write(c.t.Context(), websocket.MessageText, []byte(message)); err != nil {
		c.t.Fatal(err)
	}
}

func (c *client) read() (frame, error) {
	return c.readUntil(c.t.Context())
}

func (c *client) readUntil(ctx context.Context) (frame, error) {
	var received frame
	_, message, err := c.connection.Read(ctx)
	if err != nil {
		return received, err
	}
	return received, json.Unmarshal(message, &received)
}

func (c *client) answer() frame {
	c.t.Helper()
	ctx, cancel := context.WithTimeout(c.t.Context(), patience)
	defer cancel()
	received, err := c.readUntil(ctx)
	if err != nil {
		c.t.Fatal(err)
	}
	if received.Kind != kindResponse {
		c.t.Fatalf("received a %s, want a response", received.Kind)
	}
	return received
}

func (c *client) answerTests(pace time.Duration) *atomic.Int64 {
	var tests atomic.Int64
	go func() {
		for {
			select {
			case <-c.t.Context().Done():
				return
			case <-time.After(pace):
			}
			received, err := c.read()
			if err != nil {
				return
			}
			if received.Kind != kindRequest || received.Method != methodTest {
				continue
			}
			tests.Add(1)
			if c.write(frame{Kind: kindResponse, ID: received.ID, Error: Errorf(CodeUnknownMethod, "not here")}) != nil {
				return
			}
		}
	}()
	return &tests
}

func (c *client) wantEnd(want error) {
	c.t.Helper()
	select {
	case err := <-c.ended:
		if want != nil && !errors.Is(err, want) {
			c.t.Fatalf("the link ended with %v, want %v", err, want)
		}
	case <-time.After(patience):
		c.t.Fatal("the link did not end")
	}
}

func text(size int) json.RawMessage {
	return json.RawMessage(`"` + strings.Repeat("a", size-2) + `"`)
}
