package httpx

import (
	"bufio"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/coder/websocket"
	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/until"
)

const longCommand = 5 * time.Minute

type commandInput struct {
	Body struct {
		Text string `json:"text"`
	}
}

type bodies struct{ probe }

func (bodies) Register(api huma.API, sockets chi.Router) {
	huma.Register(api, core.Operation("ignore", http.MethodPost, "/ignore", "test", "Ignore the body", http.StatusOK),
		func(context.Context, *core.Empty) (*core.Output[string], error) {
			return &core.Output[string]{Body: "ignored"}, nil
		})
	huma.Register(api, core.Operation("run", http.MethodPost, "/run", "test", "Run a long command", http.StatusOK),
		func(ctx context.Context, input *commandInput) (*core.Output[string], error) {
			return &core.Output[string]{Body: input.Body.Text}, runFor(ctx, longCommand)
		})
	huma.Register(api, core.Operation("run-ignoring", http.MethodPost, "/run-ignoring", "test", "Run and ignore the body", http.StatusOK),
		func(ctx context.Context, _ *core.Empty) (*core.Output[string], error) {
			return &core.Output[string]{Body: "ran"}, runFor(ctx, longCommand)
		})
	sockets.Post("/plain", func(response http.ResponseWriter, request *http.Request) {
		if _, err := io.Copy(io.Discard, request.Body); err != nil {
			http.Error(response, "no body", http.StatusRequestTimeout)
			return
		}
		if err := runFor(request.Context(), longCommand); err != nil {
			http.Error(response, "the call was cancelled", http.StatusInternalServerError)
		}
	})
	sockets.Post("/own-limit", func(response http.ResponseWriter, request *http.Request) {
		controller := http.NewResponseController(response)
		_ = controller.SetReadDeadline(time.Now().Add(time.Second))
		_, err := io.Copy(io.Discard, request.Body)
		_ = controller.SetReadDeadline(time.Time{})
		if err != nil {
			http.Error(response, "no body", http.StatusRequestTimeout)
		}
	})
	sockets.Post("/upload", func(response http.ResponseWriter, request *http.Request) {
		controller := http.NewResponseController(response)
		for buffer := make([]byte, 1); ; {
			_ = controller.SetReadDeadline(time.Now().Add(30 * time.Second))
			if _, err := request.Body.Read(buffer); errors.Is(err, io.EOF) {
				return
			} else if err != nil {
				http.Error(response, "the upload stalled", http.StatusRequestTimeout)
				return
			}
		}
	})
	sockets.Get("/socket", func(response http.ResponseWriter, request *http.Request) {
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			return
		}
		kind, message, err := connection.Read(request.Context())
		if err == nil {
			_ = connection.Write(request.Context(), kind, message)
		}
		_ = connection.Close(websocket.StatusNormalClosure, "")
	})
}

func runFor(ctx context.Context, duration time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(duration):
		return nil
	}
}

type pipes struct {
	accepted chan net.Conn
	closed   chan struct{}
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
	client, server := net.Pipe()
	p.accepted <- server
	return client, nil
}

func withServer(t *testing.T, resolver identity.Resolver, use func(t *testing.T, listener pipes)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		handler, _ := NewRouter(Options{
			Version:      "test",
			Logger:       slog.New(slog.DiscardHandler),
			Resolver:     resolver,
			Policy:       identity.Policy{Logins: []string{"me@example.com"}},
			AllowedHosts: []string{"hub"},
			Modules:      []core.Module{bodies{}},
		})
		listener := pipes{accepted: make(chan net.Conn), closed: make(chan struct{})}
		server := NewServer(handler)
		finished := make(chan error, 1)
		go func() { finished <- server.Serve(listener) }()
		defer func() {
			if err := server.Close(); err != nil {
				t.Error(err)
			}
			if err := <-finished; !errors.Is(err, http.ErrServerClosed) {
				t.Error(err)
			}
			until.StillAfter(time.Minute)
		}()
		use(t, listener)
	})
}

type client struct {
	t          *testing.T
	connection net.Conn
	reader     *bufio.Reader
}

func connect(t *testing.T, listener pipes) *client {
	t.Helper()
	connection, err := listener.dial(t.Context(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := connection.SetDeadline(time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	return &client{t: t, connection: connection, reader: bufio.NewReader(connection)}
}

func (c *client) say(text string) {
	c.t.Helper()
	if _, err := io.WriteString(c.connection, text); err != nil {
		c.t.Fatalf("send %q: %v", text, err)
	}
}

func (c *client) post(path, length, body string) {
	c.t.Helper()
	c.say("POST " + BasePath + path + " HTTP/1.1\r\nHost: hub\r\nContent-Type: application/json\r\n" + length + "\r\n\r\n" + body)
}

func (c *client) wantAnswer(status int) {
	c.t.Helper()
	response, err := http.ReadResponse(c.reader, nil)
	if err != nil {
		c.t.Fatalf("read the answer: %v", err)
	}
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	if response.StatusCode != status {
		c.t.Fatalf("status = %d, want %d: %s", response.StatusCode, status, content)
	}
}

func (c *client) wantClosed() {
	c.t.Helper()
	if _, err := c.reader.ReadByte(); !errors.Is(err, io.EOF) {
		c.t.Fatalf("the connection is still in use: %v", err)
	}
}

var (
	allowed  = identity.Fixed{Caller: identity.Caller{Login: "me@example.com"}}
	stranger = identity.Fixed{Caller: identity.Caller{Login: "you@example.com"}}
)

func TestABodyThatNeverArrivesIsCutOff(t *testing.T) {
	const announced, chunked = "Content-Length: 100", "Transfer-Encoding: chunked"
	cases := map[string]struct {
		resolver     identity.Resolver
		path         string
		length, sent string
		want         int
	}{
		"from a stranger":                    {stranger, "/ignore", announced, "", http.StatusForbidden},
		"from an unknown peer":               {unknownPeer{}, "/run", announced, "{", http.StatusUnauthorized},
		"to a route without a body":          {allowed, "/ignore", announced, "", http.StatusOK},
		"to a route without a body, chunked": {allowed, "/ignore", chunked, "5\r\nab", http.StatusOK},
		"to a missing route":                 {allowed, "/nothing", announced, "", http.StatusNotFound},
		"to a route that reads it":           {allowed, "/run", announced, `{"text":`, http.StatusRequestTimeout},
		"to a handler outside the document":  {allowed, "/plain", announced, "half", http.StatusRequestTimeout},
		"to a handler that lifts the limit":  {allowed, "/own-limit", announced, "half", http.StatusRequestTimeout},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			withServer(t, testCase.resolver, func(t *testing.T, listener pipes) {
				started := time.Now()
				sender := connect(t, listener)
				sender.post(testCase.path, testCase.length, testCase.sent)
				sender.wantAnswer(testCase.want)
				sender.wantClosed()
				if waited := time.Since(started); waited > bodyTimeout+restTimeout+time.Second {
					t.Fatalf("the connection was held for %s", waited)
				}
			})
		})
	}
}

func TestALongCallOutlivesTheBodyLimit(t *testing.T) {
	const command = `{"text":"done"}`
	for name, path := range map[string]string{
		"that reads its body":   "/run",
		"that ignores its body": "/run-ignoring",
		"outside the document":  "/plain",
	} {
		t.Run(name, func(t *testing.T) {
			withServer(t, allowed, func(t *testing.T, listener pipes) {
				sender := connect(t, listener)
				for range 2 {
					started := time.Now()
					sender.post(path, "Content-Length: 15", command)
					sender.wantAnswer(http.StatusOK)
					if took := time.Since(started); took < longCommand {
						t.Fatalf("the call ended after %s", took)
					}
				}
			})
		})
	}
}

func TestAnUploadSetsItsOwnPace(t *testing.T) {
	withServer(t, allowed, func(t *testing.T, listener pipes) {
		sender := connect(t, listener)
		sender.post("/upload", "Content-Length: 20", "")
		for range 20 {
			until.StillAfter(20 * time.Second)
			sender.say("a")
		}
		sender.wantAnswer(http.StatusOK)
	})
}

func TestASocketIsNotCutOff(t *testing.T) {
	withServer(t, allowed, func(t *testing.T, listener pipes) {
		transport := &http.Transport{DialContext: listener.dial}
		defer transport.CloseIdleConnections()
		connection, _, err := websocket.Dial(t.Context(), "ws://hub"+BasePath+"/socket", &websocket.DialOptions{
			HTTPClient: &http.Client{Transport: transport},
		})
		if err != nil {
			t.Fatal(err)
		}
		until.StillAfter(longCommand)
		if err := connection.Write(t.Context(), websocket.MessageText, []byte("hello")); err != nil {
			t.Fatal(err)
		}
		if _, message, err := connection.Read(t.Context()); err != nil || !strings.EqualFold(string(message), "hello") {
			t.Fatalf("read %q, %v", message, err)
		}
		_ = connection.Close(websocket.StatusNormalClosure, "")
	})
}
