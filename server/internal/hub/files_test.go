package hub

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"tailscale.com/client/tailscale/apitype"
	"tailscale.com/ipn/ipnstate"
	"tailscale.com/tailcfg"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/files"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/node"
	nodefiles "github.com/xicko/tsynapse/server/internal/node/files"
	"github.com/xicko/tsynapse/server/internal/node/tmux"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const chunkSize = 100_000

var (
	desk   = identity.Caller{Login: "me@example.com", DeviceID: "nDESK3CNTRL", DeviceName: "desk.example.ts.net"}
	laptop = identity.Caller{Login: "me@example.com", DeviceID: "nLAPTOP4CNTRL", DeviceName: "laptop.example.ts.net"}
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == tmux.LauncherCommand {
		slog.Error("become a shell", "error", tmux.BecomeShell(os.Args[2:]))
		os.Exit(1)
	}
	home, err := os.MkdirTemp("", "tsyn-hub-test-")
	if err == nil {
		err = errors.Join(os.Setenv("HOME", home), os.Setenv("XDG_CONFIG_HOME", ""))
	}
	if err != nil {
		slog.Error("give the nodes a home of their own", "error", err)
		os.Exit(1)
	}
	result := m.Run()
	_ = os.RemoveAll(home)
	os.Exit(result)
}

type computer struct {
	tailnet tailnet
	caller  identity.Caller
	folder  string
	socket  string
	taken   *counter
}

type counter struct {
	mutex sync.Mutex
	paths []string
}

func (c *counter) add(path string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.paths = append(c.paths, path)
}

func (c *counter) content() []string {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return slices.DeleteFunc(slices.Clone(c.paths), func(path string) bool { return !strings.HasSuffix(path, "/content") })
}

func newComputers(t *testing.T) (receiver, sender computer, filesDir string) {
	t.Helper()
	filesDir = filepath.Join(t.TempDir(), "files")
	joined := newTailnet(t, config.Hub{Environment: config.Production, FilesDir: filesDir})
	for _, caller := range []identity.Caller{desk, laptop} {
		_, err := joined.hub.database.Exec(t.Context(),
			"INSERT INTO devices (id, name, hostname, os, addresses, online) VALUES ($1, $2, $2, 'linux', '{127.0.0.1}', true)", caller.DeviceID, caller.DeviceName)
		if err != nil {
			t.Fatal(err)
		}
	}
	return newComputer(t, joined, desk, laptop), newComputer(t, joined, laptop, desk), filesDir
}

func newComputer(t *testing.T, joined tailnet, caller, peer identity.Caller) computer {
	t.Helper()
	return computer{tailnet: joined, caller: caller, folder: t.TempDir(), socket: serveTailscale(t, peer), taken: &counter{}}
}

func serveTailscale(t *testing.T, peer identity.Caller) string {
	t.Helper()
	socket := "/tmp/tsyn-test-" + rand.Text()[:10]
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	answer := func(value any) http.HandlerFunc {
		return func(response http.ResponseWriter, _ *http.Request) {
			_ = json.NewEncoder(response).Encode(value)
		}
	}
	routes := http.NewServeMux()
	routes.HandleFunc("/localapi/v0/status", answer(ipnstate.Status{TailscaleIPs: []netip.Addr{netip.MustParseAddr("127.0.0.1")}}))
	routes.HandleFunc("/localapi/v0/whois", answer(apitype.WhoIsResponse{
		Node:        &tailcfg.Node{StableID: tailcfg.StableNodeID(peer.DeviceID), Name: peer.DeviceName + "."},
		UserProfile: &tailcfg.UserProfile{LoginName: peer.Login},
	}))
	server := httptest.NewUnstartedServer(routes)
	server.Listener = listener
	server.Start()
	t.Cleanup(server.Close)
	return socket
}

func (c computer) start(t *testing.T) (stop func()) {
	t.Helper()
	routes := c.tailnet.handlerFor(c.caller)
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		c.taken.add(request.URL.Path)
		routes.ServeHTTP(response, request)
	}))
	settings := config.Node{HubURL: server.URL, TailscaleSocket: c.socket, ReceiveDir: c.folder, Capabilities: []string{string(nodelink.CapabilityFiles)}}
	logger := slog.New(slog.DiscardHandler)
	linked, err := node.New(t.Context(), settings, []node.Executor{nodefiles.New(settings, io.Discard, logger)}, logger)
	if err != nil {
		t.Fatal(err)
	}
	ctx, unlink := context.WithCancel(t.Context())
	finished := make(chan error, 1)
	go func() { finished <- linked.Run(ctx) }()
	stop = sync.OnceFunc(func() {
		unlink()
		if err := <-finished; err != nil {
			t.Error(err)
		}
		server.Close()
	})
	t.Cleanup(stop)
	c.waitUntilLinked(t, true)
	return stop
}

func (c computer) waitUntilLinked(t *testing.T, linked bool) {
	t.Helper()
	eventually(t, "the link", func() bool { return c.tailnet.lists(t, c.caller) == linked })
}

func eventually(t *testing.T, what string, reached func() bool) {
	t.Helper()
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if reached() {
			return
		}
	}
	t.Fatalf("never happened: %s", what)
}

type answered struct {
	status int
	header http.Header
	body   []byte
}

func (c computer) ask(t *testing.T, method, path, key string, body map[string]any) answered {
	t.Helper()
	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	request := requestTo(t, method, path, string(encoded))
	request.Header.Set("Idempotency-Key", key)
	recorder := httptest.NewRecorder()
	c.tailnet.handlerFor(c.caller).ServeHTTP(recorder, request)
	return answered{status: recorder.Code, header: recorder.Header(), body: recorder.Body.Bytes()}
}

func (c computer) introduce(t *testing.T, content []byte, key string) files.Introduction {
	t.Helper()
	got := c.ask(t, http.MethodPost, "/upload-introductions", key, map[string]any{
		"recipientId": desk.DeviceID, "name": "holiday.mov", "sizeBytes": len(content), "sha256": sumOf(content),
	})
	coretest.WantStatus(t, got.status, http.StatusOK)
	return coretest.Decode[files.Introduction](t, got.body)
}

var anotherComputer = &http.Client{Transport: &http.Transport{}}

func sendTo(t *testing.T, introduced files.Introduction, content []byte, offset int) (answered, error) {
	t.Helper()
	end := min(offset+chunkSize, len(content))
	url := introduced.ComputerURL + httpx.BasePath + "/uploads/" + introduced.UploadID
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPatch, url, bytes.NewReader(content[offset:end]))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+introduced.SenderKey)
	request.Header.Set("Content-Type", "application/offset+octet-stream")
	request.Header.Set("Upload-Offset", strconv.Itoa(offset))
	response, err := anotherComputer.Do(request)
	if err != nil {
		return answered{}, err
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	return answered{status: response.StatusCode, header: response.Header, body: body}, err
}

func (c computer) sendThroughTheHub(t *testing.T, content []byte, key string) string {
	t.Helper()
	got := c.ask(t, http.MethodPost, "/uploads", key, map[string]any{
		"recipientId": desk.DeviceID, "name": "holiday.mov", "sizeBytes": len(content), "sha256": sumOf(content),
	})
	coretest.WantStatus(t, got.status, http.StatusCreated)
	id := coretest.Decode[files.Upload](t, got.body).ID
	request := requestTo(t, http.MethodPatch, "/uploads/"+id, string(content))
	request.Header.Set("Content-Type", "application/offset+octet-stream")
	request.Header.Set("Upload-Offset", "0")
	recorder := httptest.NewRecorder()
	c.tailnet.handlerFor(c.caller).ServeHTTP(recorder, request)
	coretest.WantStatus(t, recorder.Code, http.StatusNoContent)
	return id
}

func (c computer) file(t *testing.T, id string) files.File {
	t.Helper()
	got := c.ask(t, http.MethodGet, "/files/"+id, "", nil)
	coretest.WantStatus(t, got.status, http.StatusOK)
	return coretest.Decode[files.File](t, got.body)
}

func (c computer) wantInHistory(t *testing.T, content []byte, ways ...string) {
	t.Helper()
	var listed []files.FileArrival
	eventually(t, "the entry in the history", func() bool {
		got := c.ask(t, http.MethodGet, "/file-arrivals", "", nil)
		coretest.WantStatus(t, got.status, http.StatusOK)
		listed = coretest.Decode[core.Page[files.FileArrival]](t, got.body).Items
		return len(listed) > 0
	})
	arrived := listed[0]
	if len(listed) != 1 || !slices.Contains(ways, arrived.Way) || arrived.Name != "holiday.mov" || arrived.SizeBytes != int64(len(content)) ||
		arrived.SenderID != laptop.DeviceID || arrived.RecipientID != desk.DeviceID {
		t.Fatalf("the history is %+v", listed)
	}
}

func (c computer) wantInFolder(t *testing.T, content []byte) {
	t.Helper()
	entries, err := os.ReadDir(c.folder)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "holiday.mov" {
		t.Fatalf("the folder holds %v, want only holiday.mov", entries)
	}
	stored, err := os.ReadFile(filepath.Join(c.folder, "holiday.mov"))
	if err != nil || !bytes.Equal(stored, content) {
		t.Fatalf("the file has %d bytes, %v", len(stored), err)
	}
}

func movie() []byte {
	content := make([]byte, 5*chunkSize/2)
	for index := range content {
		content[index] = byte(index * index >> 3)
	}
	return content
}

func sumOf(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func TestAFileGoesStraightBetweenTwoComputers(t *testing.T) {
	t.Parallel()
	receiver, sender, filesDir := newComputers(t)
	receiver.start(t)
	sender.start(t)
	content := movie()
	introduced := sender.introduce(t, content, "request-1")
	for offset := 0; offset < len(content); offset += chunkSize {
		got, err := sendTo(t, introduced, content, offset)
		if err != nil {
			t.Fatal(err)
		}
		coretest.WantStatus(t, got.status, http.StatusNoContent)
		if got.header.Get("Upload-Receiver") != introduced.ReceiverKey {
			t.Fatal("another computer answered")
		}
	}
	receiver.wantInFolder(t, content)
	if entries, err := os.ReadDir(filesDir); !os.IsNotExist(err) {
		t.Fatalf("the hub stored %v, %v", entries, err)
	}
	listed := coretest.Decode[core.Page[files.File]](t, sender.ask(t, http.MethodGet, "/files", "", nil).body)
	if len(listed.Items) != 0 {
		t.Fatalf("the hub lists %+v", listed.Items)
	}
	if asked := receiver.taken.content(); len(asked) != 0 {
		t.Fatalf("the computer took %q from the hub", asked)
	}
	sender.wantInHistory(t, content, "direct")
}

func TestAFileTakesTheHubWhenTheComputerStopsAnswering(t *testing.T) {
	t.Parallel()
	receiver, sender, _ := newComputers(t)
	stop := receiver.start(t)
	content := movie()
	introduced := sender.introduce(t, content, "request-1")
	got, err := sendTo(t, introduced, content, 0)
	if err != nil {
		t.Fatal(err)
	}
	coretest.WantStatus(t, got.status, http.StatusNoContent)
	stop()
	receiver.waitUntilLinked(t, false)
	if got, err := sendTo(t, introduced, content, chunkSize); err == nil {
		t.Fatalf("a computer that is off answered %d", got.status)
	}
	refused := sender.ask(t, http.MethodPost, "/upload-introductions", "request-1", map[string]any{
		"recipientId": desk.DeviceID, "name": "holiday.mov", "sizeBytes": len(content), "sha256": sumOf(content),
	})
	coretest.WantStatus(t, refused.status, http.StatusServiceUnavailable)

	id := sender.sendThroughTheHub(t, content, "request-1")
	if waiting := sender.file(t, id); waiting.DeliveredAt != nil {
		t.Fatalf("the file was delivered to a computer that is off: %+v", waiting)
	}
	receiver.start(t)
	eventually(t, "the delivery", func() bool { return sender.file(t, id).DeliveredAt != nil })
	receiver.wantInFolder(t, content)
	sender.wantInHistory(t, content, "hub")
}

func TestAFileIsStoredOnceWhenBothWaysWereUsed(t *testing.T) {
	t.Parallel()
	for name, sent := range map[string]int{"a direct part": chunkSize, "the whole file": 3 * chunkSize} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			receiver, sender, _ := newComputers(t)
			receiver.start(t)
			content := movie()
			introduced := sender.introduce(t, content, "request-1")
			for offset := 0; offset < sent; offset += chunkSize {
				got, err := sendTo(t, introduced, content, offset)
				if err != nil {
					t.Fatal(err)
				}
				coretest.WantStatus(t, got.status, http.StatusNoContent)
			}
			id := sender.sendThroughTheHub(t, content, "request-1")
			eventually(t, "the delivery", func() bool { return sender.file(t, id).DeliveredAt != nil })
			receiver.wantInFolder(t, content)
			sender.wantInHistory(t, content, "hub", "direct")
		})
	}
}
