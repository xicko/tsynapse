package send

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/files"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/until"
)

type realHub struct {
	t      *testing.T
	sender *Sender
	phone  *httptest.Server
	seen   chan struct{}
}

func newRealHub(t *testing.T) *realHub {
	t.Helper()
	fixture := coretest.New(databasetest.New(t))
	fixture.Dependencies.Config.FilesDir = filepath.Join(t.TempDir(), "files")
	fixture.Devices.Items = []core.Device{
		{ID: coretest.Caller.DeviceID, Name: coretest.Caller.DeviceName, Address: netip.MustParseAddr("127.0.0.1")},
		{ID: pocket, Name: "pocket.example.ts.net", ReceivesFiles: true, FetchesStraight: true},
	}
	service := files.New(fixture.Dependencies)
	h := &realHub{t: t, seen: make(chan struct{})}
	serve := func(deviceID string) *httptest.Server {
		caller := coretest.Caller
		caller.DeviceID = deviceID
		handler, _ := httpx.NewRouter(httpx.Options{
			Version:      "test",
			Logger:       fixture.Dependencies.Logger,
			Resolver:     identity.Fixed{Caller: caller},
			Policy:       identity.Policy{Logins: []string{caller.Login}},
			AllowedHosts: []string{"127.0.0.1"},
			Modules:      []core.Module{service},
		})
		routes := http.NewServeMux()
		routes.Handle("/", handler)
		routes.HandleFunc("POST /api/v1/uploads", func(response http.ResponseWriter, request *http.Request) {
			<-h.seen
			handler.ServeHTTP(response, request)
		})
		routes.HandleFunc("GET /api/v1/devices/"+pocket, answer(`{"facts":{"fetchesStraight":true}}`))
		server := httptest.NewServer(routes)
		t.Cleanup(server.Close)
		return server
	}
	h.phone = serve(pocket)
	sender, err := New(Options{
		Settings: config.Node{HubURL: serve(coretest.Caller.DeviceID).URL}, Patience: time.Minute, Report: func(Progress) {}, Wait: func(error) {},
	})
	if err != nil {
		t.Fatal(err)
	}
	sender.ready.tailnet = &fakeTailnet{caller: pocket}
	sender.waits = waits{comes: never, silent: never, settles: never, soon: instantly, later: instantly, seldom: instantly}
	h.sender = sender
	return h
}

func (h *realHub) ask(method, address string, header http.Header, body string) (*http.Response, []byte) {
	h.t.Helper()
	request, err := http.NewRequestWithContext(h.t.Context(), method, address, bytes.NewReader([]byte(body)))
	if err != nil {
		h.t.Fatal(err)
	}
	request.Header = header
	response, err := (&http.Client{Timeout: time.Minute}).Do(request)
	if err != nil {
		h.t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		h.t.Fatal(err)
	}
	return response, content
}

func (h *realHub) waiting(isReady func(files.WaitingFile) bool) files.WaitingFile {
	h.t.Helper()
	var found files.WaitingFile
	until.True(h.t, "the phone hears of the file", func() bool {
		_, content := h.ask(http.MethodGet, h.phone.URL+"/api/v1/waiting-files?offered=true", http.Header{}, "")
		var page core.Page[files.WaitingFile]
		if err := json.Unmarshal(content, &page); err != nil || len(page.Items) != 1 {
			return false
		}
		found = page.Items[0]
		return isReady(found)
	})
	return found
}

func (h *realHub) begin(ctx context.Context, content []byte) <-chan sent {
	path := write(h.t, content)
	done := make(chan sent, 1)
	go func() {
		way, err := h.sender.Send(ctx, Parcel{Path: path, Recipient: Recipient{ID: pocket}})
		done <- sent{way, err}
	}()
	return done
}

func TestTheRealHubLetsAPhoneFetchStraight(t *testing.T) {
	t.Parallel()
	content := someContent(4500)
	h := newRealHub(t)
	done := h.begin(t.Context(), content)
	offered := h.waiting(func(waiting files.WaitingFile) bool { return waiting.Offer != nil })
	var response *http.Response
	var got []byte
	until.True(t, "the sender keeps the file ready", func() bool {
		response, got = h.ask(http.MethodGet, offered.Offer.URL+"/api/v1/files/"+offered.ID+"/content", http.Header{"Authorization": {"Bearer " + offered.Offer.FetchKey}}, "")
		return response.StatusCode == http.StatusOK
	})
	if response.Header.Get("Upload-Receiver") != offered.Offer.ProofKey || !bytes.Equal(got, content) {
		t.Fatalf("%d bytes arrived with %v", len(got), response.Header)
	}
	if answer, _ := h.ask(http.MethodPut, h.phone.URL+"/api/v1/files/"+offered.ID+"/delivery", http.Header{"Content-Type": {"application/json"}}, "{}"); answer.StatusCode != http.StatusNoContent {
		t.Fatalf("the hub answers the phone with %s", answer.Status)
	}
	if got := <-done; got.way != Direct || got.err != nil {
		t.Fatalf("Send() = %q, %v", got.way, got.err)
	}
}

func TestTheRealHubTakesTheFileWithTheSameID(t *testing.T) {
	t.Parallel()
	content := someContent(4500)
	h := newRealHub(t)
	h.sender.waits.comes = 0
	done := h.begin(t.Context(), content)
	offered := h.waiting(func(waiting files.WaitingFile) bool { return waiting.Offer != nil })
	close(h.seen)
	if got := <-done; got.way != Through || got.err != nil {
		t.Fatalf("Send() = %q, %v", got.way, got.err)
	}
	onHub := h.waiting(func(waiting files.WaitingFile) bool { return waiting.Offer == nil })
	if _, got := h.ask(http.MethodGet, h.phone.URL+"/api/v1/files/"+offered.ID+"/content", http.Header{}, ""); onHub.ID != offered.ID || !bytes.Equal(got, content) {
		t.Fatalf("the offer was %s, and the hub has %s with %d bytes", offered.ID, onHub.ID, len(got))
	}
}
