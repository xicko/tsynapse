package send

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/config"
)

const thisComputer = "localhost"

type kept struct {
	upload
	content bytes.Buffer
	about   map[string]any
}

type storage struct {
	t      *testing.T
	proof  string
	key    string
	server *httptest.Server

	mutex   sync.Mutex
	uploads map[uuid.UUID]*kept
	byKey   map[string]uuid.UUID
	named   map[string]uuid.UUID
	append  func(count int) (accept int64, status int)
	appends int
	refuse  map[string]int

	chunk         int64
	knowsNoGroups bool
}

func newStorage(t *testing.T) *storage {
	t.Helper()
	s := &storage{t: t, chunk: 1000, uploads: map[uuid.UUID]*kept{}, byKey: map[string]uuid.UUID{}, named: map[string]uuid.UUID{}, refuse: map[string]int{}}
	routes := http.NewServeMux()
	routes.HandleFunc("POST /api/v1/uploads", s.create)
	routes.HandleFunc("GET /api/v1/uploads/{id}", s.tell)
	routes.HandleFunc("PATCH /api/v1/uploads/{id}", s.receive)
	routes.HandleFunc("DELETE /api/v1/uploads/{id}", s.discard)
	routes.HandleFunc("GET /api/v1/devices", answer(`{"items":[
		{"id":"me","name":"laptop.example.ts.net","displayName":"laptop","hostname":"laptop","current":true},
		{"id":"localhost","name":"desk.example.ts.net","displayName":"Desk","hostname":"studio","online":true},
		{"id":"n3","name":"old-phone.example.ts.net","displayName":"old phone","hostname":"localhost-3","online":true},
		{"id":"n4","name":"pocket.example.ts.net","displayName":"pocket","online":true,"facts":{"receivesFiles":true}},
		{"id":"n5","name":"pocket-two.example.ts.net","displayName":"pocket two","facts":{"receivesFiles":true}}]}`))
	routes.HandleFunc("GET /api/v1/nodes", answer(`{"items":[
		{"id":"localhost","capabilities":["battery","files"],"connected":true},{"id":"n3","capabilities":["battery"]}]}`))
	s.server = httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if s.proof != "" {
			response.Header().Set("Upload-Receiver", s.proof)
			if request.Header.Get("Authorization") != "Bearer "+s.key {
				problem(response, http.StatusNotFound)
				return
			}
		}
		if status := s.refusalFor(request.Method + " " + request.URL.Path); status != 0 {
			problem(response, status)
			return
		}
		routes.ServeHTTP(response, request)
	}))
	t.Cleanup(s.server.Close)
	return s
}

func answer(text string) http.HandlerFunc {
	return func(response http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(response, text) }
}

func problem(response http.ResponseWriter, status int) {
	response.WriteHeader(status)
	_, _ = io.WriteString(response, `{"detail":"problem `+strconv.Itoa(status)+`"}`)
}

func (s *storage) refusalFor(call string) int {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.refuse[call]
}

func (s *storage) put(size int64) uuid.UUID {
	return s.putAs(uuid.New(), size)
}

func (s *storage) putAs(id uuid.UUID, size int64) uuid.UUID {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.uploads[id] = &kept{upload: upload{ID: id, SizeBytes: size, MaxChunkBytes: s.chunk}}
	return id
}

func (s *storage) create(response http.ResponseWriter, request *http.Request) {
	about := map[string]any{}
	if err := json.NewDecoder(request.Body).Decode(&about); err != nil {
		s.t.Error(err)
	}
	if _, isTold := about["group"]; isTold && s.knowsNoGroups {
		problem(response, http.StatusUnprocessableEntity)
		return
	}
	size, _ := about["sizeBytes"].(float64)
	key := request.Header.Get("Idempotency-Key")
	s.mutex.Lock()
	id, isKnown := s.byKey[key]
	offered, isOffered := s.named[key]
	s.mutex.Unlock()
	switch {
	case isKnown:
	case isOffered:
		id = s.putAs(offered, int64(size))
	default:
		id = s.put(int64(size))
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.byKey[key] = id
	s.uploads[id].about = about
	response.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(response).Encode(s.uploads[id].upload)
}

func (s *storage) tell(response http.ResponseWriter, request *http.Request) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	found, isKnown := s.uploads[uuid.MustParse(request.PathValue("id"))]
	if !isKnown {
		problem(response, http.StatusNotFound)
		return
	}
	_ = json.NewEncoder(response).Encode(found.upload)
}

func (s *storage) receive(response http.ResponseWriter, request *http.Request) {
	chunk, err := io.ReadAll(request.Body)
	if err != nil {
		return
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.appends++
	accept, status := int64(len(chunk)), 0
	if s.append != nil {
		accept, status = s.append(s.appends)
		accept = min(accept, int64(len(chunk)))
	}
	id := uuid.MustParse(request.PathValue("id"))
	found, isKnown := s.uploads[id]
	if !isKnown || status == http.StatusNotFound {
		delete(s.uploads, id)
		for key, one := range s.byKey {
			if one == id {
				delete(s.byKey, key)
			}
		}
		problem(response, http.StatusNotFound)
		return
	}
	if request.Header.Get("Upload-Offset") != strconv.FormatInt(found.ReceivedBytes, 10) {
		problem(response, http.StatusConflict)
		return
	}
	found.content.Write(chunk[:accept])
	found.ReceivedBytes += accept
	if status == http.StatusBadGateway {
		panic(http.ErrAbortHandler)
	}
	if status != 0 {
		problem(response, status)
		return
	}
	response.Header().Set("Upload-Offset", strconv.FormatInt(found.ReceivedBytes, 10))
	response.WriteHeader(http.StatusNoContent)
}

func (s *storage) discard(response http.ResponseWriter, request *http.Request) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	delete(s.uploads, uuid.MustParse(request.PathValue("id")))
	response.WriteHeader(http.StatusNoContent)
}

func (s *storage) wantNothing() {
	s.t.Helper()
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if len(s.uploads) != 0 {
		s.t.Fatalf("the hub has %d uploads", len(s.uploads))
	}
}

func (s *storage) only() *kept {
	s.t.Helper()
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if len(s.uploads) != 1 {
		s.t.Fatalf("there are %d uploads, want 1", len(s.uploads))
	}
	for _, one := range s.uploads {
		return one
	}
	return nil
}

func newSender(t *testing.T, hub *storage) *Sender {
	t.Helper()
	sender, err := New(Options{
		Settings: config.Node{HubURL: hub.server.URL},
		Patience: time.Minute,
		Report:   func(Progress) {},
		Wait:     func(error) {},
	})
	if err != nil {
		t.Fatal(err)
	}
	sender.pause = func(ctx context.Context, _ time.Duration) error { return ctx.Err() }
	return sender
}

func write(t *testing.T, content []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "report.pdf")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func someContent(size int) []byte {
	content := make([]byte, size)
	for index := range content {
		content[index] = byte(index * 7)
	}
	return content
}
