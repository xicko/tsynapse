package filerequests

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/send"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const thisHub = "n9"

type fakeHub struct {
	device  string
	refusal atomic.Pointer[error]
	told    chan nodelink.FileNotSent
}

func newHub(device string) *fakeHub {
	return &fakeHub{device: device, told: make(chan nodelink.FileNotSent, 10)}
}

func (h *fakeHub) Hub() string { return h.device }

func (h *fakeHub) Call(_ context.Context, method string, parameters, _ any) error {
	report, isReport := parameters.(nodelink.FileNotSent)
	if method != nodelink.MethodFileNotSent || !isReport {
		return errors.New("unexpected " + method)
	}
	if refusal := h.refusal.Load(); refusal != nil {
		return *refusal
	}
	h.told <- report
	return nil
}

func requestsWith(t *testing.T, sending func(ctx context.Context, parcel send.Parcel) error) *Requests {
	t.Helper()
	made := New(config.Node{}, slog.New(slog.DiscardHandler), nodelink.MethodFileNotSent)
	made.send = sending
	made.guarded = func() []string { return nil }
	t.Cleanup(made.StopAll)
	return made
}

func ask(t *testing.T, r *Requests, request nodelink.FileRequest) (nodelink.FilePromised, error) {
	t.Helper()
	if request.LargestBytes == 0 {
		request.LargestBytes = 1000
	}
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	return r.Take(t.Context(), thisHub, body)
}

func write(t *testing.T, path, content string) string {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestOnlyANormalFileIsSent(t *testing.T) {
	t.Parallel()
	folder, elsewhere := t.TempDir(), t.TempDir()
	file := write(t, filepath.Join(elsewhere, "report.pdf"), "twelve bytes")
	toFile, toFolder, toNothing := filepath.Join(folder, "latest.pdf"), filepath.Join(folder, "all"), filepath.Join(folder, "lost")
	for link, target := range map[string]string{toFile: file, toFolder: elsewhere, toNothing: filepath.Join(elsewhere, "gone")} {
		if err := os.Symlink(target, link); err != nil {
			t.Skip("this computer makes no links", err)
		}
	}
	for name, test := range map[string]struct {
		path string
		code nodelink.Code
		size int64
	}{
		"a file":                    {path: file, size: 12},
		"a link that leads to one":  {path: toFile, size: 12},
		"a folder":                  {path: elsewhere, code: nodelink.CodeInvalid},
		"a link that leads to one ": {path: toFolder, code: nodelink.CodeInvalid},
		"a link that leads nowhere": {path: toNothing, code: nodelink.CodeNotFound},
		"a file that vanished":      {path: filepath.Join(folder, "gone"), code: nodelink.CodeNotFound},
		"a path without a root":     {path: "report.pdf", code: nodelink.CodeInvalid},
	} {
		sent := make(chan send.Parcel, 1)
		requests := requestsWith(t, func(_ context.Context, parcel send.Parcel) error {
			sent <- parcel
			return nil
		})
		promised, err := ask(t, requests, nodelink.FileRequest{Key: "one", Path: test.path, RecipientID: "n1", KeepSeconds: 60})
		if test.code != "" {
			if !nodelink.HasCode(err, test.code) || requests.IsRunning() || err != nil && strings.Contains(err.Error(), folder) {
				t.Errorf("%s = %+v, %v", name, promised, err)
			}
			continue
		}
		if err != nil || promised != (nodelink.FilePromised{Name: filepath.Base(test.path), SizeBytes: test.size}) {
			t.Errorf("%s = %+v, %v", name, promised, err)
			continue
		}
		if parcel := until.Received(t, sent); parcel.Path != test.path || parcel.Recipient.ID != "n1" || parcel.Keep != time.Minute || parcel.Request != "one" {
			t.Errorf("%s was sent as %+v", name, parcel)
		}
	}
}

func TestAFileThatCanHoldAKeyIsNotSentUnasked(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	key, plain := write(t, filepath.Join(folder, "server.pem"), "key"), write(t, filepath.Join(folder, "report.pdf"), "text")
	link := filepath.Join(folder, "short")
	if err := os.Symlink(key, link); err != nil {
		t.Skip("this computer makes no links", err)
	}
	for path, isPrivate := range map[string]bool{key: true, link: true, plain: false} {
		sent := make(chan send.Parcel, 1)
		requests := requestsWith(t, func(_ context.Context, parcel send.Parcel) error {
			sent <- parcel
			return nil
		})
		promised, err := ask(t, requests, nodelink.FileRequest{Key: "one", Path: path, OnlyHarmless: true})
		if err != nil || promised.IsPrivate != isPrivate || requests.IsRunning() && isPrivate {
			t.Errorf("%s is %+v, %v", filepath.Base(path), promised, err)
		}
		if promised, err = ask(t, requests, nodelink.FileRequest{Key: "one", Path: path}); err != nil || promised.IsPrivate {
			t.Errorf("%s after an approval is %+v, %v", filepath.Base(path), promised, err)
		}
		if parcel := until.Received(t, sent); parcel.Path != path {
			t.Errorf("sent %+v", parcel)
		}
	}
}

func TestALargerFileIsOnlyMeasured(t *testing.T) {
	t.Parallel()
	requests := requestsWith(t, func(context.Context, send.Parcel) error {
		t.Error("it was sent")
		return nil
	})
	path := write(t, filepath.Join(t.TempDir(), "disk.img"), "twelve bytes")
	promised, err := ask(t, requests, nodelink.FileRequest{Key: "one", Path: path, LargestBytes: 11})
	if err != nil || !promised.TooLarge || promised.SizeBytes != 12 || requests.IsRunning() {
		t.Fatalf("a larger file = %+v, %v", promised, err)
	}
}

func TestAProtectedFolderIsLeftAlone(t *testing.T) {
	t.Parallel()
	folder, outside := t.TempDir(), t.TempDir()
	resolved, err := filepath.EvalSymlinks(folder)
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(outside, "notes")
	if err := os.Symlink(write(t, filepath.Join(resolved, "notes.txt"), "private"), link); err != nil {
		t.Skip("this computer makes no links", err)
	}
	requests := requestsWith(t, func(context.Context, send.Parcel) error { return nil })
	requests.guarded = func() []string { return []string{resolved} }
	for _, path := range []string{filepath.Join(resolved, "notes.txt"), filepath.Join(strings.ToUpper(resolved), "notes.txt"), outside + "/x/../notes", link} {
		if _, err := ask(t, requests, nodelink.FileRequest{Key: path, Path: path}); !nodelink.HasCode(err, nodelink.CodeInvalid) || !strings.Contains(err.Error(), "full disk access") {
			t.Errorf("%s = %v", path, err)
		}
	}
	if _, err := ask(t, requests, nodelink.FileRequest{Key: "other", Path: write(t, filepath.Join(outside, "other.txt"), "")}); err != nil {
		t.Errorf("a file outside = %v", err)
	}
}

func TestTheSameRequestSendsOnce(t *testing.T) {
	t.Parallel()
	path := write(t, filepath.Join(t.TempDir(), "report.pdf"), "twelve bytes")
	synctest.Test(t, func(t *testing.T) {
		sent := 0
		var outcome error
		requests := requestsWith(t, func(context.Context, send.Parcel) error {
			sent++
			return outcome
		})
		again := func(wanted int, request nodelink.FileRequest) {
			t.Helper()
			if promised, err := ask(t, requests, request); err != nil || promised.SizeBytes != 12 {
				t.Fatalf("Take() = %+v, %v", promised, err)
			}
			synctest.Wait()
			if sent != wanted {
				t.Fatalf("it was sent %d times, want %d", sent, wanted)
			}
		}
		first := nodelink.FileRequest{Key: "first", Path: path, RecipientID: "n1"}
		again(1, first)
		again(1, first)
		again(2, nodelink.FileRequest{Key: "second", Path: path, RecipientID: "n1"})
		if _, err := ask(t, requests, nodelink.FileRequest{Key: "first", Path: path, RecipientID: "n2"}); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("the key of another request = %v", err)
		}
		outcome = send.ErrChanged
		again(3, nodelink.FileRequest{Key: "third", Path: path})
		outcome = nil
		again(4, nodelink.FileRequest{Key: "third", Path: path})
		until.StillAfter(remembered + time.Second)
		again(5, first)
	})
}

func TestTwoFilesGoAtOnceAndTheOthersWait(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		sending, over := atomic.Int64{}, make(chan struct{})
		requests := requestsWith(t, func(ctx context.Context, _ send.Parcel) error {
			sending.Add(1)
			select {
			case <-over:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
		for _, name := range []string{"one", "two", "three"} {
			if _, err := ask(t, requests, nodelink.FileRequest{Key: name, Path: write(t, filepath.Join(folder, name), name)}); err != nil {
				t.Fatal(err)
			}
		}
		synctest.Wait()
		if sending.Load() != atOnce || !requests.IsRunning() {
			t.Fatalf("%d files go at once", sending.Load())
		}
		over <- struct{}{}
		synctest.Wait()
		if sending.Load() != 3 {
			t.Fatalf("%d files were begun after one ended", sending.Load())
		}
		requests.StopAll()
		synctest.Wait()
		if requests.IsRunning() || len(requests.untold) > 0 {
			t.Fatal("something goes on after everything was stopped")
		}
	})
}

func TestTheHubHearsWhatFailedWhenItIsBack(t *testing.T) {
	t.Parallel()
	path := write(t, filepath.Join(t.TempDir(), "report.pdf"), "twelve bytes")
	synctest.Test(t, func(t *testing.T) {
		requests := requestsWith(t, func(context.Context, send.Parcel) error { return send.ErrChanged })
		hub, lost := newHub(thisHub), nodelink.ErrDisconnected
		hub.refusal.Store(&lost)
		go requests.TellFailures(t.Context(), hub)
		if _, err := ask(t, requests, nodelink.FileRequest{Key: "one", Path: path, RecipientID: "n1"}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		hub.refusal.Store(nil)
		until.StillAfter(tellAgain + time.Second)
		if len(hub.told) != 1 || <-hub.told != (nodelink.FileNotSent{Name: "report.pdf", RecipientID: "n1", Reason: "it changed while it was sent"}) {
			t.Fatal("the hub did not hear of it once")
		}
	})
}

func TestAFailureIsNotToldToAnotherHub(t *testing.T) {
	t.Parallel()
	requests := requestsWith(t, nil)
	requests.untold = []failure{{hub: "n8", report: nodelink.FileNotSent{Name: "secret"}}}
	hub := newHub(thisHub)
	requests.tell(t.Context(), hub)
	if len(hub.told) > 0 || len(requests.untold) > 0 {
		t.Fatal("another hub heard the name")
	}
}

func TestAFullHubGetsNothingOfTheFile(t *testing.T) {
	t.Parallel()
	var received atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		switch request.Method + " " + request.URL.Path {
		case "POST /api/v1/upload-introductions":
			response.WriteHeader(http.StatusServiceUnavailable)
		case "GET /api/v1/devices/n1":
			_, _ = io.WriteString(response, `{"id":"n1"}`)
		case "POST /api/v1/uploads":
			response.WriteHeader(http.StatusInsufficientStorage)
			_, _ = io.WriteString(response, `{"detail":"there is not enough free space on the hub"}`)
		default:
			received.Add(1)
			response.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	requests := New(config.Node{HubURL: server.URL}, slog.New(slog.DiscardHandler), nodelink.MethodFileNotSent)
	t.Cleanup(requests.StopAll)
	requests.guarded = func() []string { return nil }
	hub := newHub(thisHub)
	go requests.TellFailures(t.Context(), hub)
	path := write(t, filepath.Join(t.TempDir(), "report.pdf"), "twelve bytes")
	if _, err := ask(t, requests, nodelink.FileRequest{Key: "one", Path: path, RecipientID: "n1"}); err != nil {
		t.Fatal(err)
	}
	if told := until.Received(t, hub.told); told.Reason != "there is not enough free space on the hub" || received.Load() > 0 {
		t.Fatalf("the hub heard %+v and got %d parts", told, received.Load())
	}
}
