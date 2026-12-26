package files

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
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

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const patience = time.Minute

type ownClock struct {
	mutex sync.Mutex
	now   time.Time
}

func (c *ownClock) Now() time.Time {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.now
}

func (c *ownClock) advance(duration time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.now = c.now.Add(duration)
}

type publication struct {
	kind events.Type
	id   string
}

type recorder struct {
	mutex sync.Mutex
	seen  []publication
}

func (r *recorder) Publish(kind events.Type, data any) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	id := ""
	switch about := data.(type) {
	case events.FileData:
		id = about.FileID
	case events.FileGroupData:
		id = about.GroupID
	}
	r.seen = append(r.seen, publication{kind: kind, id: id})
}

func (r *recorder) count(kind events.Type, id string) int {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	total := 0
	for _, publication := range r.seen {
		if publication.kind == kind && publication.id == id {
			total++
		}
	}
	return total
}

type harness struct {
	t         *testing.T
	fixture   *coretest.Fixture
	events    *recorder
	clock     *ownClock
	directory string
	service   *Service
	url       string
	client    *http.Client
	shelf     *shelf
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{
		t:         t,
		fixture:   coretest.New(databasetest.New(t)),
		events:    &recorder{},
		clock:     &ownClock{now: time.Now().UTC().Truncate(time.Microsecond)},
		directory: filepath.Join(t.TempDir(), "files"),
	}
	h.fixture.Dependencies.Events = h.events
	h.fixture.Dependencies.Now = h.clock.Now
	h.fixture.Dependencies.Config.FilesDir = h.directory
	h.restart()
	return h
}

func (h *harness) restart() {
	h.t.Helper()
	h.service = New(h.fixture.Dependencies)
	h.service.leases.quiet = slowPatience
	h.service.leases.grace = slowPatience
	h.setFree(1 << 40)
	if h.shelf != nil {
		h.shelf.contents = h.service
		h.service.UseOwner(h.shelf)
	}
	h.callAs(coretest.Caller.DeviceID)
}

func (h *harness) callAs(deviceID string) {
	h.t.Helper()
	caller := coretest.Caller
	caller.DeviceID = deviceID
	server := httptest.NewServer(h.handlerFor(caller))
	h.t.Cleanup(server.Close)
	h.url, h.client = server.URL+httpx.BasePath, server.Client()
}

func (h *harness) handlerFor(caller identity.Caller) http.Handler {
	modules := []core.Module{h.service}
	if h.shelf != nil {
		modules = append(modules, h.shelf)
	}
	handler, _ := httpx.NewRouter(httpx.Options{
		Version:      "test",
		Logger:       h.fixture.Dependencies.Logger,
		Resolver:     identity.Fixed{Caller: caller},
		Policy:       identity.Policy{Logins: []string{coretest.Caller.Login}},
		AllowedHosts: []string{"127.0.0.1"},
		Modules:      modules,
	})
	return handler
}

func (h *harness) setFree(free int64) {
	h.service.measure = func(string) (diskspace.Space, error) { return diskspace.Space{Free: free, Total: 1 << 41}, nil }
}

type answer struct {
	status int
	header http.Header
	body   []byte
}

func (h *harness) send(ctx context.Context, method, path string, headers map[string]string, body io.Reader) (answer, error) {
	request, err := http.NewRequestWithContext(ctx, method, h.url+path, body)
	if err != nil {
		return answer{}, err
	}
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	response, err := h.client.Do(request)
	if err != nil {
		return answer{}, err
	}
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	return answer{status: response.StatusCode, header: response.Header, body: content}, err
}

func (h *harness) call(method, path string, headers map[string]string, body io.Reader) answer {
	h.t.Helper()
	got, err := h.send(h.t.Context(), method, path, headers, body)
	if err != nil {
		h.t.Fatalf("%s %s: %v", method, path, err)
	}
	return got
}

func (h *harness) get(path string) answer {
	h.t.Helper()
	return h.call(http.MethodGet, path, nil, nil)
}

func (h *harness) remove(path string) answer {
	h.t.Helper()
	return h.call(http.MethodDelete, path, nil, nil)
}

func (h *harness) removeTogether(fields map[string]any) answer {
	h.t.Helper()
	encoded, err := json.Marshal(fields)
	if err != nil {
		h.t.Fatal(err)
	}
	return h.call(http.MethodPost, "/file-deletions", map[string]string{"Content-Type": "application/json"}, bytes.NewReader(encoded))
}

func (h *harness) propose(fields map[string]any) answer {
	h.t.Helper()
	return h.proposeWith("", fields)
}

func (h *harness) proposeWith(key string, fields map[string]any) answer {
	h.t.Helper()
	encoded, err := json.Marshal(fields)
	if err != nil {
		h.t.Fatal(err)
	}
	headers := map[string]string{"Content-Type": "application/json"}
	if key != "" {
		headers["Idempotency-Key"] = key
	}
	return h.call(http.MethodPost, "/uploads", headers, bytes.NewReader(encoded))
}

func (h *harness) create(fields map[string]any) Upload {
	h.t.Helper()
	got := h.propose(fields)
	h.want(got, http.StatusCreated)
	return coretest.Decode[Upload](h.t, got.body)
}

func appendHeaders(offset int64) map[string]string {
	return map[string]string{"Content-Type": chunkType, "Upload-Offset": strconv.FormatInt(offset, 10)}
}

func (h *harness) append(id string, offset int64, chunk []byte) answer {
	h.t.Helper()
	return h.call(http.MethodPatch, "/uploads/"+id, appendHeaders(offset), bytes.NewReader(chunk))
}

func (h *harness) store(name string, content []byte) File {
	h.t.Helper()
	upload := h.create(map[string]any{"name": name, "sizeBytes": len(content), "sha256": hashOf(content)})
	if len(content) > 0 {
		h.wantAppended(h.append(upload.ID, 0, content), int64(len(content)), "complete")
	}
	return h.file(upload.ID)
}

func (h *harness) file(id string) File {
	h.t.Helper()
	got := h.get("/files/" + id)
	h.want(got, http.StatusOK)
	return coretest.Decode[File](h.t, got.body)
}

func (h *harness) received(id string) int64 {
	h.t.Helper()
	got := h.get("/uploads/" + id)
	h.want(got, http.StatusOK)
	return coretest.Decode[Upload](h.t, got.body).ReceivedBytes
}

func (h *harness) want(got answer, status int) {
	h.t.Helper()
	if got.status != status {
		h.t.Fatalf("status = %d, want %d: %s", got.status, status, got.body)
	}
	if status >= http.StatusBadRequest && got.header.Get("Content-Type") != "application/problem+json" {
		h.t.Fatalf("a problem came as %q", got.header.Get("Content-Type"))
	}
}

func (h *harness) wantOffset(got answer, status int, offset int64) {
	h.t.Helper()
	h.want(got, status)
	if value := got.header.Get("Upload-Offset"); value != strconv.FormatInt(offset, 10) {
		h.t.Fatalf("Upload-Offset = %q, want %d", value, offset)
	}
}

func (h *harness) wantAppended(got answer, offset int64, state string) {
	h.t.Helper()
	h.wantOffset(got, http.StatusNoContent, offset)
	if value := got.header.Get("Upload-Status"); value != state {
		h.t.Fatalf("Upload-Status = %q, want %q", value, state)
	}
}

func (h *harness) wantContent(id string, want []byte) {
	h.t.Helper()
	got := h.get("/files/" + id + "/content")
	h.want(got, http.StatusOK)
	if !bytes.Equal(got.body, want) {
		h.t.Fatalf("the content has %d bytes with hash %s, want %d bytes with hash %s", len(got.body), hashOf(got.body), len(want), hashOf(want))
	}
}

func (h *harness) wantOnDisk(id string, want bool) {
	h.t.Helper()
	_, err := os.Stat(h.path(id))
	if err != nil && !os.IsNotExist(err) {
		h.t.Fatal(err)
	}
	if (err == nil) != want {
		h.t.Fatalf("%s on disk = %v, want %v", id, err == nil, want)
	}
}

func (h *harness) path(id string) string {
	return filepath.Join(h.directory, id)
}

func (h *harness) execute(statement string, arguments ...any) {
	h.t.Helper()
	if _, err := h.fixture.Dependencies.Database.Exec(h.t.Context(), statement, arguments...); err != nil {
		h.t.Fatal(err)
	}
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

func (h *harness) eventuallyWritten(id string, size int64) {
	h.t.Helper()
	h.eventually(fmt.Sprintf("%d bytes on disk", size), func() bool {
		information, err := os.Stat(h.path(id))
		return err == nil && information.Size() == size
	})
}

type slowAppend struct {
	h      *harness
	body   *io.PipeWriter
	cancel context.CancelFunc
	result chan answer
}

func (h *harness) startAppend(id string, offset int64) *slowAppend {
	h.t.Helper()
	ctx, cancel := context.WithCancel(h.t.Context())
	h.t.Cleanup(cancel)
	reader, writer := io.Pipe()
	running := &slowAppend{h: h, body: writer, cancel: cancel, result: make(chan answer, 1)}
	go func() {
		got, err := h.send(ctx, http.MethodPatch, "/uploads/"+id, appendHeaders(offset), reader)
		if err != nil {
			got = answer{body: []byte(err.Error())}
		}
		running.result <- got
		reader.Close()
	}()
	return running
}

func (a *slowAppend) write(chunk []byte) {
	a.h.t.Helper()
	if _, err := a.body.Write(chunk); err != nil {
		a.h.t.Fatalf("write to a running append: %v", err)
	}
}

func (a *slowAppend) finish() answer {
	a.h.t.Helper()
	a.body.Close()
	return a.wait()
}

func (a *slowAppend) wait() answer {
	a.h.t.Helper()
	select {
	case got := <-a.result:
		return got
	case <-time.After(patience):
		a.h.t.Fatal("the append never ended")
		return answer{}
	}
}

func hashOf(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func pattern(size int, seed byte) []byte {
	content := make([]byte, size)
	for index := range content {
		content[index] = byte(index*7+index>>8) + seed
	}
	return content
}

func newID(t *testing.T) string {
	t.Helper()
	id, err := uuid.NewV7()
	if err != nil {
		t.Fatal(err)
	}
	return id.String()
}
