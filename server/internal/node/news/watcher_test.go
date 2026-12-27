package news

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/idle"
)

var patience = until.Patience()

func nodeIsSilent() bool { return false }

type liveHub struct {
	t       *testing.T
	server  *httptest.Server
	routes  *http.ServeMux
	sockets chan *websocket.Conn

	mutex    sync.Mutex
	notes    string
	requests map[string]int
}

func newLiveHub(t *testing.T) *liveHub {
	t.Helper()
	h := &liveHub{t: t, sockets: make(chan *websocket.Conn, 8), notes: empty, requests: map[string]int{}}
	routes := http.NewServeMux()
	h.routes = routes
	routes.HandleFunc("/api/v1/events", func(response http.ResponseWriter, request *http.Request) {
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			t.Error(err)
			return
		}
		ctx := connection.CloseRead(context.WithoutCancel(request.Context()))
		_ = connection.Write(ctx, websocket.MessageText, []byte(`{"id":"1","type":"ready"}`))
		h.sockets <- connection
		<-ctx.Done()
	})
	routes.HandleFunc("/api/v1/me", h.say(func() string { return me }))
	routes.HandleFunc("/api/v1/notes", h.say(func() string { return h.notes }))
	routes.HandleFunc("/api/v1/", h.say(func() string { return empty }))
	h.server = httptest.NewServer(routes)
	t.Cleanup(h.server.Close)
	return h
}

func (h *liveHub) say(answer func() string) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		h.mutex.Lock()
		defer h.mutex.Unlock()
		h.requests[request.URL.Path]++
		_, _ = io.WriteString(response, answer())
	}
}

func (h *liveHub) store(id, body string) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.notes = `{"items":[{"id":"` + id + `","deviceId":"phone","deviceName":"phone","body":"` + body + `"}]}`
}

func (h *liveHub) asked(path string) int {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return h.requests[path]
}

func (h *liveHub) socket() *websocket.Conn {
	h.t.Helper()
	select {
	case connection := <-h.sockets:
		return connection
	case <-time.After(patience):
		h.t.Fatal("the watcher did not connect")
		return nil
	}
}

func (h *liveHub) publish(connection *websocket.Conn, event string) {
	h.t.Helper()
	if err := connection.Write(h.t.Context(), websocket.MessageText, []byte(event)); err != nil {
		h.t.Fatal(err)
	}
}

func (h *liveHub) waitUntilRead() {
	h.t.Helper()
	until.True(h.t, "the watcher reads what is there", func() bool { return h.asked("/api/v1/file-entries") > 0 })
}

type running struct {
	t        *testing.T
	messages chan Message
	logs     *strings.Builder
	stop     context.CancelFunc
	ended    chan error
}

func watch(t *testing.T, settings config.Node) *running {
	t.Helper()
	reading, writing := io.Pipe()
	r := &running{t: t, messages: make(chan Message, 8), logs: &strings.Builder{}, ended: make(chan error, 1)}
	watcher, err := New(settings, "", nodeIsSilent, writing, slog.New(slog.NewJSONHandler(r.logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	watcher.presence.look = func(context.Context) (idle.State, error) { return idle.State{}, nil }
	ctx, stop := context.WithCancel(t.Context())
	r.stop = stop
	go func() {
		r.ended <- watcher.Run(ctx)
		_ = writing.Close()
	}()
	go func() {
		defer close(r.messages)
		for lines := bufio.NewScanner(reading); lines.Scan(); {
			var line struct {
				Message
				Waiting *int `json:"waiting"`
			}
			if err := json.Unmarshal(lines.Bytes(), &line); err != nil {
				t.Errorf("a line is not a message: %v", err)
			}
			if line.Waiting == nil {
				r.messages <- line.Message
			}
		}
	}()
	return r
}

func (r *running) next() Message {
	r.t.Helper()
	select {
	case message := <-r.messages:
		return message
	case <-time.After(patience):
		r.t.Fatal("no message came")
		return Message{}
	}
}

func (r *running) end() (rest []Message, logs string) {
	r.t.Helper()
	r.stop()
	select {
	case err := <-r.ended:
		if err != nil {
			r.t.Fatalf("Run() = %v, want a clean end", err)
		}
	case <-time.After(patience):
		r.t.Fatal("the watcher did not end")
	}
	for message := range r.messages {
		rest = append(rest, message)
	}
	return rest, r.logs.String()
}

func TestWhatCameWhileTheHubWasAwayIsShownOnceWhenItIsBack(t *testing.T) {
	t.Parallel()
	hub := newLiveHub(t)
	watcher := watch(t, config.Node{HubURL: hub.server.URL})
	first := hub.socket()
	hub.waitUntilRead()
	if err := first.CloseNow(); err != nil {
		t.Fatal(err)
	}
	const text = "Buy milk <b>& honey</b>"
	hub.store("1", text)
	second := hub.socket()
	if message := watcher.next(); message != (Message{Name: "note:1", Title: "phone", Body: text, About: About{Category: "note", NoteID: "1"}}) {
		t.Fatalf("shown %v", message)
	}
	hub.publish(second, `{"id":"2","type":"note.created"}`)
	hub.publish(second, `{"id":"3","type":"something.new"}`)
	if err := second.CloseNow(); err != nil {
		t.Fatal(err)
	}
	hub.socket()
	time.Sleep(100 * time.Millisecond)
	rest, logs := watcher.end()
	if len(rest) != 0 {
		t.Fatalf("shown again: %v", rest)
	}
	for _, wanted := range []string{`"msg":"linked to the hub","device":"localhost","capabilities":[]`, `"msg":"the hub link is down"`} {
		if !strings.Contains(logs, wanted) {
			t.Errorf("the log lacks %s: %s", wanted, logs)
		}
	}
	if strings.Contains(logs, "milk") {
		t.Fatalf("the log contains a message: %s", logs)
	}
}

func TestAnEventThatCannotBeReadConnectsAgain(t *testing.T) {
	t.Parallel()
	hub := newLiveHub(t)
	watcher := watch(t, config.Node{HubURL: hub.server.URL})
	hub.publish(hub.socket(), "not an event")
	hub.socket()
	watcher.end()
}

func TestTheWatcherEndsWhenNobodyReadsIt(t *testing.T) {
	t.Parallel()
	hub := newLiveHub(t)
	reading, writing := io.Pipe()
	watcher, err := New(config.Node{HubURL: hub.server.URL}, "", nodeIsSilent, writing, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	ended := make(chan error, 1)
	go func() { ended <- watcher.Run(t.Context()) }()
	go func() { _, _ = io.Copy(io.Discard, reading) }()
	hub.waitUntilRead()
	gone := errors.New("the desktop app is gone")
	if err := reading.CloseWithError(gone); err != nil {
		t.Fatal(err)
	}
	hub.store("1", "Buy milk")
	hub.publish(hub.socket(), `{"id":"2","type":"note.created"}`)
	select {
	case err := <-ended:
		if !errors.Is(err, gone) {
			t.Fatalf("Run() = %v, want %v", err, gone)
		}
	case <-time.After(patience):
		t.Fatal("the watcher goes on without a reader")
	}
}

func TestAWrongAddressIsRefusedAtTheStart(t *testing.T) {
	t.Parallel()
	for _, address := range []string{"", "ftp://hub.test", "http://hub.test:port"} {
		if _, err := New(config.Node{HubURL: address}, "", nodeIsSilent, io.Discard, slog.New(slog.DiscardHandler)); err == nil {
			t.Errorf("%q was taken", address)
		}
	}
}

func TestNumbersOfASessionAreNoReasonToAskTheHub(t *testing.T) {
	t.Parallel()
	hub := newLiveHub(t)
	watcher := watch(t, config.Node{HubURL: hub.server.URL})
	connection := hub.socket()
	hub.waitUntilRead()
	const list = "/api/v1/agent-sessions"
	before := hub.asked(list)
	hub.publish(connection, `{"id":"2","type":"agent.session.updated","data":{"sessionId":"one","numbers":{"room":{"used":1,"size":2}}}}`)
	hub.store("0194", "the first note")
	hub.publish(connection, `{"id":"3","type":"note.created","data":{"noteId":"0194"}}`)
	watcher.next()
	if asked := hub.asked(list); asked != before {
		t.Fatalf("numbers made the watcher ask %d times", asked-before)
	}
	watcher.end()
}
