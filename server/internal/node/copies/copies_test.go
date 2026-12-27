package copies

import (
	"archive/tar"
	"bytes"
	"context"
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

	"github.com/xicko/tsynapse/server/internal/backup"
	"github.com/xicko/tsynapse/server/internal/backuplink"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	hubID    = "0197c0de-0000-7000-8000-000000000001"
	firstDay = "tsynapse-2026-12-22T040000Z.tar"
	nextDay  = "tsynapse-2026-12-23T040000Z.tar"
)

func sum(content string) string {
	digest := sha256.Sum256([]byte(content))
	return hex.EncodeToString(digest[:])
}

func backupOf(t *testing.T, contents ...string) string {
	t.Helper()
	list := []backup.Content{}
	for _, content := range contents {
		list = append(list, backup.Content{Size: int64(len(content)), SHA256: sum(content)})
	}
	encoded, err := json.Marshal(list)
	if err != nil {
		t.Fatal(err)
	}
	described, err := json.Marshal(map[string]any{"format": 2, "contents": sum(string(encoded))})
	if err != nil {
		t.Fatal(err)
	}
	checksums, err := json.Marshal(map[string]string{"backup.json": sum(string(described)), "contents.json": sum(string(encoded))})
	if err != nil {
		t.Fatal(err)
	}
	var packed bytes.Buffer
	archive := tar.NewWriter(&packed)
	for _, entry := range []struct {
		name    string
		content []byte
	}{{"backup.json", described}, {"contents.json", encoded}, {"checksums.json", checksums}} {
		header := &tar.Header{Name: entry.name, Size: int64(len(entry.content)), Mode: 0o600, Typeflag: tar.TypeReg}
		if err := archive.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if _, err := archive.Write(entry.content); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return packed.String()
}

type fakeHub struct {
	mutex    sync.Mutex
	newest   string
	refusal  error
	served   map[string]string
	cut      map[string]int
	stall    map[string]int
	offsets  []string
	reports  []backuplink.Copied
	asked    int
	finished chan struct{}
}

func (h *fakeHub) publish(t *testing.T, name string, contents ...string) {
	t.Helper()
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.newest = name
	h.served["/api/v1/backups/"+name+"/content"] = backupOf(t, contents...)
	for _, content := range contents {
		h.served["/api/v1/backup-contents/"+sum(content)] = content
	}
}

func (h *fakeHub) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	h.mutex.Lock()
	content, found := h.served[request.URL.Path]
	offset, _ := strconv.Atoi(request.URL.Query().Get("offset"))
	cut, isCut := h.cut[request.URL.Path]
	stall, isStalled := h.stall[request.URL.Path]
	delete(h.cut, request.URL.Path)
	delete(h.stall, request.URL.Path)
	h.offsets = append(h.offsets, request.URL.Path[strings.LastIndex(request.URL.Path, "/")+1:]+"@"+strconv.Itoa(offset))
	h.mutex.Unlock()
	if !found {
		response.WriteHeader(http.StatusNotFound)
		return
	}
	rest := content[offset:]
	response.Header().Set("Content-Length", strconv.Itoa(len(rest)))
	if isCut || isStalled {
		_, _ = response.Write([]byte(rest[:max(cut, stall)]))
		_ = http.NewResponseController(response).Flush()
	}
	if isStalled {
		<-h.finished
	}
	if isCut || isStalled {
		panic(http.ErrAbortHandler)
	}
	_, _ = response.Write([]byte(rest))
}

func (h *fakeHub) Call(_ context.Context, method string, parameters, result any) error {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if method == backuplink.MethodCopied {
		h.reports = append(h.reports, parameters.(backuplink.Copied))
		return nil
	}
	h.asked++
	if h.refusal != nil {
		return h.refusal
	}
	*result.(*backuplink.Newest) = backuplink.Newest{HubID: hubID, Name: h.newest, Size: int64(len(h.served["/api/v1/backups/"+h.newest+"/content"]))}
	return nil
}

func (h *fakeHub) last() backuplink.Copied {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if len(h.reports) == 0 {
		return backuplink.Copied{}
	}
	return h.reports[len(h.reports)-1]
}

type desk struct {
	*Executor
	hub    *fakeHub
	folder string
}

func newDesk(t *testing.T) desk {
	t.Helper()
	hub := &fakeHub{served: map[string]string{}, cut: map[string]int{}, stall: map[string]int{}, finished: make(chan struct{})}
	server := httptest.NewServer(hub)
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(hub.finished) })
	folder := filepath.Join(t.TempDir(), "backups")
	made := New(config.Node{HubURL: server.URL}, func() (string, error) { return folder, nil }, slog.New(slog.DiscardHandler))
	made.firstRetry = time.Millisecond
	if err := made.Available(t.Context()); err != nil {
		t.Fatal(err)
	}
	return desk{Executor: made, hub: hub, folder: folder}
}

func (d desk) run(t *testing.T) (stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	ended := make(chan error, 1)
	go func() { ended <- d.Run(ctx, d.hub) }()
	stop = sync.OnceFunc(func() {
		cancel()
		if err := until.Received(t, ended); err != nil {
			t.Error(err)
		}
	})
	t.Cleanup(stop)
	return stop
}

func (d desk) wantCopy(t *testing.T, name string, contents ...string) {
	t.Helper()
	d.eventually(t, "the copy", func() bool { return d.hub.last().Name == name && d.hub.last().Problem == "" })
	for _, content := range contents {
		stored, err := os.ReadFile(filepath.Join(d.folder, hubID, "contents", sum(content)))
		if err != nil || string(stored) != content {
			t.Fatalf("a content has %d bytes, %v", len(stored), err)
		}
	}
	if _, err := os.Stat(filepath.Join(d.folder, hubID, name)); err != nil {
		t.Fatal(err)
	}
}

func (d desk) eventually(t *testing.T, what string, reached func() bool) {
	t.Helper()
	for deadline := time.Now().Add(until.Patience()); !reached(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("never happened: %s, the hub heard %+v", what, d.hub.last())
		}
	}
}

func (d desk) count(request string) (count int) {
	d.hub.mutex.Lock()
	defer d.hub.mutex.Unlock()
	for _, seen := range d.hub.offsets {
		if seen == request {
			count++
		}
	}
	return count
}

func TestANewBackupIsFetchedWhenTheHubSaysSo(t *testing.T) {
	t.Parallel()
	desk := newDesk(t)
	desk.hub.publish(t, firstDay, "a photo", "a letter")
	desk.run(t)
	desk.wantCopy(t, firstDay, "a photo", "a letter")
	desk.hub.publish(t, nextDay, "a photo", "a letter", "a song")
	if _, err := desk.Handlers(nil)[backuplink.MethodLook](t.Context(), nil, nil); err != nil {
		t.Fatal(err)
	}
	desk.wantCopy(t, nextDay, "a song")
	if desk.count(sum("a photo")+"@0") != 1 || desk.count(sum("a song")+"@0") != 1 {
		t.Fatalf("asked for %v", desk.hub.offsets)
	}
}

func TestACutConnectionGoesOnWhereItStopped(t *testing.T) {
	t.Parallel()
	desk := newDesk(t)
	desk.source.silent = 200 * time.Millisecond
	video, song := strings.Repeat("a video ", 50_000), strings.Repeat("a song ", 50_000)
	desk.hub.publish(t, firstDay, video, song)
	desk.hub.cut["/api/v1/backup-contents/"+sum(video)] = 100_000
	desk.hub.stall["/api/v1/backup-contents/"+sum(song)] = 70_000
	desk.run(t)
	desk.wantCopy(t, firstDay, video, song)
	for _, checksum := range []string{sum(video), sum(song)} {
		if desk.count(checksum+"@0") != 1 {
			t.Errorf("a file was fetched from its start again: %v", desk.hub.offsets)
		}
	}
	if len(desk.hub.reports) != 1 {
		t.Errorf("a short interruption was reported: %+v", desk.hub.reports)
	}
}

func TestANodeThatStartsAgainGoesOnWhereItStopped(t *testing.T) {
	t.Parallel()
	first := newDesk(t)
	video := strings.Repeat("a video ", 50_000)
	first.hub.publish(t, firstDay, video)
	first.hub.stall["/api/v1/backup-contents/"+sum(video)] = 100_000
	stop := first.run(t)
	part := filepath.Join(first.folder, hubID, "contents", sum(video)+".part")
	first.eventually(t, "the first part", func() bool {
		information, err := os.Stat(part)
		return err == nil && information.Size() == 100_000
	})
	if first.Busy() == "" {
		t.Error("a computer that fetches a copy may fall asleep")
	}
	stop()
	again := New(first.settings, first.Executor.folder, slog.New(slog.DiscardHandler))
	if err := again.Available(t.Context()); err != nil {
		t.Fatal(err)
	}
	second := desk{Executor: again, hub: first.hub, folder: first.folder}
	second.run(t)
	second.wantCopy(t, firstDay, video)
	if second.count(sum(video)+"@100000") != 1 {
		t.Fatalf("asked for %v", second.hub.offsets)
	}
}

func TestTheHubHearsWhichFileIsDamaged(t *testing.T) {
	t.Parallel()
	desk := newDesk(t)
	desk.hub.publish(t, firstDay, "a photo", "a letter")
	desk.hub.served["/api/v1/backup-contents/"+sum("a photo")] = "a photu"
	desk.run(t)
	desk.eventually(t, "the report", func() bool {
		last := desk.hub.last()
		return last.Name == firstDay && len(last.Unusable) == 1 && last.Unusable[0] == sum("a photo") && last.Problem != ""
	})
	if _, err := os.Stat(filepath.Join(desk.folder, hubID, firstDay)); !os.IsNotExist(err) {
		t.Fatalf("a backup that is not complete counts, %v", err)
	}
	desk.hub.publish(t, nextDay, "a letter")
	if _, err := desk.Handlers(nil)[backuplink.MethodLook](t.Context(), nil, nil); err != nil {
		t.Fatal(err)
	}
	desk.wantCopy(t, nextDay, "a letter")
	if desk.count(sum("a letter")+"@0") != 1 {
		t.Fatalf("asked for %v", desk.hub.offsets)
	}
}

func TestAComputerThatMayNotKeepCopiesWaitsQuietly(t *testing.T) {
	t.Parallel()
	for name, refusal := range map[string]error{
		"nobody allowed it": nodelink.Errorf(nodelink.CodeForbidden, "no"),
		"an older hub":      nodelink.Errorf(nodelink.CodeUnknownMethod, "no"),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			desk := newDesk(t)
			desk.hub.refusal = refusal
			waiting := &keeper{executor: desk.Executor, hub: desk.hub}
			if wait := waiting.look(t.Context()); wait != lookInterval || len(desk.hub.reports) != 0 {
				t.Fatalf("waits %v and reported %+v", wait, desk.hub.reports)
			}
			if _, err := os.Stat(desk.folder); !os.IsNotExist(err) {
				t.Fatalf("there is a folder for copies, %v", err)
			}
		})
	}
}

func TestFailuresAreTriedAgainLessAndLessOften(t *testing.T) {
	t.Parallel()
	desk := newDesk(t)
	desk.firstRetry = firstRetry
	desk.hub.refusal = errors.New("the database is away")
	waiting := &keeper{executor: desk.Executor, hub: desk.hub}
	var waits []time.Duration
	for range 9 {
		waits = append(waits, waiting.look(t.Context()))
	}
	if waits[0] != firstRetry || waits[1] != 30*time.Second || waits[8] != lastRetry {
		t.Fatalf("waits %v", waits)
	}
	desk.hub.refusal = nil
	desk.hub.publish(t, firstDay, "a photo")
	if wait := waiting.look(t.Context()); wait != lookInterval || waiting.failures != 0 {
		t.Fatalf("waits %v after it works", wait)
	}
}

func TestAnIdFromTheHubIsNoPath(t *testing.T) {
	t.Parallel()
	desk := newDesk(t)
	waiting := &keeper{executor: desk.Executor, hub: desk.hub}
	for _, newest := range []backuplink.Newest{{HubID: "../../elsewhere", Name: firstDay}, {HubID: hubID, Name: "../../" + firstDay}} {
		if err := waiting.keep(t.Context(), newest); err == nil {
			t.Fatalf("took %+v", newest)
		}
	}
	entries, err := os.ReadDir(filepath.Join(desk.folder, hubID))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".tar") || strings.HasSuffix(entry.Name(), ".part") {
			t.Fatalf("stored %s", entry.Name())
		}
	}
}
