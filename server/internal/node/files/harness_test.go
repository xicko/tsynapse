package files

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	sender       = "n-sender"
	plentyOfRoom = 1 << 42
)

var here = netip.MustParseAddr("127.0.0.1")

type fakeTailnet struct {
	mutex  sync.Mutex
	device string
	err    error
}

func (t *fakeTailnet) Resolve(context.Context, string) (identity.Caller, error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return identity.Caller{DeviceID: t.device}, t.err
}

func (t *fakeTailnet) HasAddress(_ context.Context, address netip.Addr) (bool, error) {
	return address == here, nil
}

func (t *fakeTailnet) callIs(device string, err error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.device, t.err = device, err
}

type syncBuffer struct {
	mutex  sync.Mutex
	buffer bytes.Buffer
}

func (b *syncBuffer) Write(content []byte) (int, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.buffer.Write(content)
}

func (b *syncBuffer) String() string {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.buffer.String()
}

type harness struct {
	t         *testing.T
	directory string
	tailnet   *fakeTailnet
	logs      *syncBuffer
	*reception
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	directory := realDirectory(t)
	received, err := openFolder(directory)
	if err != nil {
		t.Fatal(err)
	}
	received.measure = func(string) (diskspace.Space, error) { return diskspace.Space{Free: plentyOfRoom}, nil }
	h := &harness{t: t, directory: directory, tailnet: &fakeTailnet{device: sender}, logs: &syncBuffer{}}
	h.reception = &reception{
		folder:   received,
		tailnet:  h.tailnet,
		stored:   newLedger(),
		patience: usualPatience,
		logger:   slog.New(slog.NewTextHandler(h.logs, &slog.HandlerOptions{Level: slog.LevelDebug})),
		arrivals: map[string]*arrival{},
	}
	t.Cleanup(h.close)
	return h
}

func realDirectory(t *testing.T) string {
	t.Helper()
	directory, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return directory
}

func (h *harness) setFree(free int64) {
	h.folder.mutex.Lock()
	defer h.folder.mutex.Unlock()
	h.folder.measure = func(string) (diskspace.Space, error) { return diskspace.Space{Free: free}, nil }
}

func described(name string, content []byte) nodelink.FileExpect {
	return nodelink.FileExpect{
		SenderID:  sender,
		Key:       "request-1",
		Name:      name,
		SizeBytes: int64(len(content)),
		SHA256:    hashOf(content),
		Address:   here,
	}
}

func (h *harness) introduce(wanted nodelink.FileExpect) introduction {
	h.t.Helper()
	expected, err := h.expect(h.t.Context(), wanted)
	if err != nil {
		h.t.Fatal(err)
	}
	host := netip.AddrPortFrom(wanted.Address, expected.Port).String()
	return introduction{t: h.t, FileExpected: expected, url: "http://" + host + "/api/v1/uploads/" + expected.UploadID}
}

type introduction struct {
	nodelink.FileExpected
	t   *testing.T
	url string
}

type answer struct {
	status int
	header http.Header
	body   string
}

func (i introduction) request(ctx context.Context, method string, headers map[string]string, body io.Reader) *http.Request {
	i.t.Helper()
	request, err := http.NewRequestWithContext(ctx, method, i.url, body)
	if err != nil {
		i.t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+i.SenderKey)
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	return request
}

func (i introduction) isGone() bool {
	got, err := exchange(i.request(i.t.Context(), http.MethodGet, nil, http.NoBody))
	return err != nil || got.status == http.StatusNotFound
}

func (i introduction) send(request *http.Request) answer {
	i.t.Helper()
	got, err := exchange(request)
	if err != nil {
		i.t.Fatal(err)
	}
	return got
}

var oneConnectionEach = &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}

func exchange(request *http.Request) (answer, error) {
	response, err := oneConnectionEach.Do(request)
	if err != nil {
		return answer{}, err
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	return answer{status: response.StatusCode, header: response.Header, body: string(body)}, err
}

func (i introduction) ask(method string) answer {
	i.t.Helper()
	return i.send(i.request(i.t.Context(), method, nil, http.NoBody))
}

func chunkHeaders(offset int64) map[string]string {
	return map[string]string{"Upload-Offset": strconv.FormatInt(offset, 10), "Content-Type": chunkType}
}

func (i introduction) append(offset int64, content []byte) answer {
	i.t.Helper()
	return i.send(i.request(i.t.Context(), http.MethodPatch, chunkHeaders(offset), bytes.NewReader(content)))
}

func (i introduction) want(got answer, status int) {
	i.t.Helper()
	if got.status != status {
		i.t.Fatalf("status = %d, want %d: %s", got.status, status, got.body)
	}
}

func (i introduction) wantAppended(got answer, offset int64, state string) {
	i.t.Helper()
	i.want(got, http.StatusNoContent)
	if got.header.Get("Upload-Offset") != strconv.FormatInt(offset, 10) || got.header.Get("Upload-Status") != state {
		i.t.Fatalf("the chunk was answered with %v, want %d %s", got.header, offset, state)
	}
}

func (i introduction) received() int64 {
	i.t.Helper()
	got := i.ask(http.MethodGet)
	i.want(got, http.StatusOK)
	var reached progress
	if err := json.Unmarshal([]byte(got.body), &reached); err != nil {
		i.t.Fatal(err)
	}
	return reached.ReceivedBytes
}

type slowBody struct {
	*io.PipeWriter
	answered chan error
	got      answer
}

func (b *slowBody) wait() {
	if err := <-b.answered; err != nil {
		b.got = answer{body: err.Error()}
	}
}

func (i introduction) startAppend(offset int64, length int64) *slowBody {
	i.t.Helper()
	reader, writer := io.Pipe()
	request := i.request(i.t.Context(), http.MethodPatch, chunkHeaders(offset), reader)
	request.ContentLength = length
	started := &slowBody{PipeWriter: writer, answered: make(chan error, 1)}
	go func() {
		got, err := exchange(request)
		started.got = got
		_ = reader.CloseWithError(errors.New("the request ended"))
		started.answered <- err
	}()
	return started
}

func (h *harness) names() []string {
	h.t.Helper()
	entries, err := os.ReadDir(h.directory)
	if err != nil {
		h.t.Fatal(err)
	}
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func (h *harness) wantNames(want ...string) {
	h.t.Helper()
	slices.Sort(want)
	if got := h.names(); !slices.Equal(got, want) {
		h.t.Fatalf("the folder holds %q, want %q", got, want)
	}
}

func (h *harness) wantContent(name string, want []byte) {
	h.t.Helper()
	got, err := os.ReadFile(filepath.Join(h.directory, name))
	if err != nil {
		h.t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		h.t.Fatalf("%s holds %d other bytes, want %d", name, len(got), len(want))
	}
}

func (h *harness) wantSettled() {
	h.t.Helper()
	eventually(h.t, "no promised space", func() bool {
		h.folder.mutex.Lock()
		defer h.folder.mutex.Unlock()
		return h.folder.promised == 0
	})
	if parts := slices.DeleteFunc(h.names(), func(name string) bool { return !strings.HasPrefix(name, partPrefix) }); len(parts) > 0 {
		h.t.Fatalf("unfinished files are left: %q", parts)
	}
}

func (h *harness) setPatience(change func(*patience)) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	change(&h.patience)
}

func (h *harness) isOpen() bool {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return h.door != nil
}

func eventually(t *testing.T, what string, reached func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !reached() {
		if time.Now().After(deadline) {
			t.Fatalf("waited too long for %s", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func pattern(size int, seed byte) []byte {
	content := make([]byte, size)
	for index := range content {
		content[index] = byte(index*7) + seed
	}
	return content
}

func hashOf(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}
