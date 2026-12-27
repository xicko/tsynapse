//go:build unix

package update

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/installed"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/release"
	"github.com/xicko/tsynapse/server/internal/release/releasetest"
)

const (
	oldRelease = "2026-12-01-aaaaaaaaaaaa"
	newRelease = "2026-12-24-bbbbbbbbbbbb"
	nextOne    = "2026-12-31-cccccccccccc"

	oldTime = 1_764_547_200

	works        = "echo linked\nwhile read -r word; do [ \"$word\" = leave ] && exit 0; done\nexit 0"
	endsAtOnce   = "echo 'goroutine 1' >&2\necho 'panic: the new program is broken' >&2\necho 'exit status 2' >&2\nexit 2"
	saysWhy      = "echo 'tsyn: the settings cannot be read' >&2\nexit 1"
	hangs        = "while read -r word; do :; done\nexit 0"
	hangsForever = "exec sleep 600"
	linksAndEnds = "echo linked\nexit 1"

	patience = time.Minute
)

var system = release.System{OS: "linux", Arch: "arm64"}

func programThat(version, behaviour string) string {
	return "#!/bin/sh\nif [ \"$1\" = version ]; then echo " + version + "; exit 0; fi\n" + behaviour + "\n"
}

type fakeHub struct {
	*httptest.Server

	mutex    sync.Mutex
	list     []byte
	content  string
	packed   []byte
	cutAfter int
	isAway   bool
	opens    chan struct{}
	asked    []string
}

func newHub(t *testing.T) *fakeHub {
	t.Helper()
	hub := &fakeHub{}
	routes := http.NewServeMux()
	routes.HandleFunc("GET /readyz", hub.ready)
	routes.HandleFunc("GET /api/v1/programs", hub.programs)
	routes.HandleFunc("GET /api/v1/programs/{name}", hub.program)
	hub.Server = httptest.NewServer(routes)
	t.Cleanup(hub.Close)
	return hub
}

func (h *fakeHub) ready(response http.ResponseWriter, _ *http.Request) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.asked = append(h.asked, "ready")
	if h.isAway {
		response.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	response.WriteHeader(http.StatusNoContent)
}

func (h *fakeHub) programs(response http.ResponseWriter, _ *http.Request) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.asked = append(h.asked, "programs")
	if h.list == nil {
		response.WriteHeader(http.StatusNotFound)
		return
	}
	_, _ = response.Write(h.list)
}

func (h *fakeHub) program(response http.ResponseWriter, request *http.Request) {
	h.mutex.Lock()
	content, packed, cut, opens := h.content, h.packed, h.cutAfter, h.opens
	h.cutAfter = 0
	h.asked = append(h.asked, strings.TrimSpace("program "+request.Header.Get("Range")))
	h.mutex.Unlock()
	if opens != nil {
		<-opens
	}
	if packed != nil && request.Header.Get("Range") == "" {
		if request.Header.Get("Accept-Encoding") != "gzip" {
			response.WriteHeader(http.StatusNotAcceptable)
			return
		}
		response.Header().Set("Content-Encoding", "gzip")
		content = string(packed)
	}
	if cut > 0 {
		response.Header().Set("Content-Length", strconv.Itoa(len(content)))
		_, _ = response.Write([]byte(content[:cut]))
		return
	}
	response.Header().Set("ETag", strconv.Quote(checksum(content)))
	http.ServeContent(response, request, "", time.Time{}, strings.NewReader(content))
}

func (h *fakeHub) pack(t *testing.T, content string) {
	t.Helper()
	var packed bytes.Buffer
	writer := gzip.NewWriter(&packed)
	_, err := writer.Write([]byte(content))
	if err := errors.Join(err, writer.Close()); err != nil {
		t.Fatal(err)
	}
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.packed = packed.Bytes()
}

func (h *fakeHub) questions() string {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return strings.Join(h.asked, ", ")
}

func (h *fakeHub) setAway(isAway bool) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.isAway = isAway
}

func (h *fakeHub) keepWaiting() (open func()) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.opens = make(chan struct{})
	return sync.OnceFunc(func() { close(h.opens) })
}

func checksum(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

func describe(version string, builtAt int64, content string) release.Release {
	return release.Release{Version: version, BuiltAt: builtAt, Programs: []release.Program{{
		Name: "tsyn-linux-arm64", OS: "linux", Arch: "arm64", SizeBytes: int64(len(content)), SHA256: checksum(content),
	}}}
}

func (h *fakeHub) offer(t *testing.T, offered any, content string) {
	t.Helper()
	list, err := json.Marshal(offered)
	if err != nil {
		t.Fatal(err)
	}
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.list, h.content = list, content
}

type laptop struct {
	*Updater
	hub   *fakeHub
	key   releasetest.Key
	place installed.Place
	first string
}

func quick() Pace {
	return Pace{
		Idle: patience, Look: 5 * time.Millisecond, FirstRetry: 5 * time.Millisecond, LastRetry: 20 * time.Millisecond,
		AfterTrial: 5 * time.Millisecond, Farewell: time.Millisecond, Answer: patience,
		Trial: TrialPace{Starts: 2, Proven: 20 * time.Millisecond, Patience: patience, Probe: 5 * time.Millisecond, Pause: time.Millisecond, Leaving: patience},
	}
}

func newLaptop(t *testing.T) *laptop {
	t.Helper()
	hub := newHub(t)
	made := &laptop{hub: hub, key: releasetest.NewKey(t), place: installed.At(t.TempDir(), "linux"), first: programThat(oldRelease, works)}
	if err := os.WriteFile(made.place.Program(), []byte(made.first), installed.Mode); err != nil {
		t.Fatal(err)
	}
	requests, err := node.NewHubRequests(config.Node{HubURL: hub.URL})
	if err != nil {
		t.Fatal(err)
	}
	settings := t.TempDir()
	made.start(Options{
		Release: oldRelease, BuiltAt: oldTime, Place: made.place, Arguments: []string{"node", "--settings", "a file"},
		Record: filepath.Join(settings, installed.RecordName), LearnedKeys: filepath.Join(settings, installed.KeysName),
		Key: made.key.Public, Hub: requests, Pace: quick(),
		Logger: slog.New(slog.DiscardHandler),
	})
	return made
}

func (l *laptop) start(options Options) {
	l.Updater = New(options)
	l.system = func() (release.System, error) { return system, nil }
}

func (l *laptop) startAgain(change func(options *Options)) {
	options := l.options
	if change != nil {
		change(&options)
	}
	l.start(options)
}

func (l *laptop) release(t *testing.T, version string, builtAt int64, behaviour string) string {
	t.Helper()
	content := programThat(version, behaviour)
	l.hub.offer(t, l.key.Sign(t, describe(version, builtAt, content)), content)
	return content
}

type doing func() string

func (d doing) Holds() string { return d() }
func (d doing) Rest() string  { return d() }

type staysOpen struct{ t *testing.T }

func (staysOpen) Holds() string { return "" }

func (s staysOpen) Rest() string {
	s.t.Error("the computer refuses work for an update that does not come")
	return ""
}

func nothingRuns() string { return "" }

func (l *laptop) care(t *testing.T, rest func() string) <-chan bool {
	t.Helper()
	left := make(chan bool, 1)
	go func() { left <- l.Care(t.Context(), doing(rest)) }()
	return left
}

func (l *laptop) mustLeave(t *testing.T, left <-chan bool) {
	t.Helper()
	select {
	case leaves := <-left:
		if !leaves || !l.IsReady() {
			t.Fatalf("the node goes on, %+v", l.Update())
		}
	case <-time.After(patience):
		t.Fatalf("the node does not leave, %+v", l.Update())
	}
}

func (l *laptop) waitFor(t *testing.T, state nodelink.UpdateState, reason string) {
	t.Helper()
	for deadline := time.Now().Add(patience); ; time.Sleep(time.Millisecond) {
		now := l.Update()
		if now.State == state && strings.Contains(now.Reason, reason) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the update is %+v, want %s because of %q", now, state, reason)
		}
	}
}

func (l *laptop) wantFiles(t *testing.T, program, previous string) {
	t.Helper()
	for path, want := range map[string]string{l.place.Program(): program, l.place.Previous(): previous} {
		content, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if string(content) != want {
			t.Errorf("%s is\n%s\nwant\n%s", filepath.Base(path), content, want)
		}
	}
	if parts := l.place.Parts(); len(parts) > 0 {
		t.Errorf("left behind: %q", parts)
	}
}

func (l *laptop) wantNext(t *testing.T, program string) {
	t.Helper()
	if content, err := os.ReadFile(l.place.Next()); err != nil || string(content) != program {
		t.Fatalf("the program that waits is\n%s\n%v", content, err)
	}
}

func (l *laptop) known(t *testing.T) record {
	t.Helper()
	found, err := readRecord(l.options.Record)
	if err != nil {
		t.Fatal(err)
	}
	return found
}
