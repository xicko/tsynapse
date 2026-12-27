package send

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	pocket    = "n4"
	never     = time.Hour
	instantly = time.Millisecond
)

type fakeTailnet struct {
	mutex  sync.Mutex
	caller string
}

func (f *fakeTailnet) Addresses(context.Context) ([]netip.Addr, error) {
	return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
}

func (f *fakeTailnet) Resolve(context.Context, string) (identity.Caller, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return identity.Caller{DeviceID: f.caller}, nil
}

type standOffer struct {
	offer
	port uint16
	size int64
}

type offerBench struct {
	t       *testing.T
	hub     *storage
	sender  *Sender
	tailnet *fakeTailnet
	offered chan standOffer
	logged  *lockedBuffer
	uploads func(*http.Request)
	broken  chan struct{}

	mutex  sync.Mutex
	offers map[string]*standOffer
	keys   []string
	most   int
}

type lockedBuffer struct {
	mutex  sync.Mutex
	buffer bytes.Buffer
}

func (b *lockedBuffer) Write(content []byte) (int, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.buffer.Write(content)
}

func newOfferBench(t *testing.T) *offerBench {
	t.Helper()
	b := &offerBench{
		t: t, hub: newStorage(t), tailnet: &fakeTailnet{caller: pocket}, offered: make(chan standOffer, 100),
		logged: &lockedBuffer{}, uploads: func(*http.Request) {}, broken: make(chan struct{}), offers: map[string]*standOffer{},
	}
	next := b.hub.server.Config.Handler
	routes := http.NewServeMux()
	routes.HandleFunc("GET /api/v1/devices/"+pocket, answer(`{"facts":{"fetchesStraight":true}}`))
	routes.HandleFunc("GET /api/v1/devices/n5", answer(`{"facts":{"receivesFiles":true}}`))
	routes.HandleFunc("POST /api/v1/file-offers", b.open)
	routes.HandleFunc("POST /api/v1/file-offers/{id}/renewals", b.renew)
	routes.HandleFunc("DELETE /api/v1/file-offers/{id}", b.withdraw)
	routes.HandleFunc("/", func(response http.ResponseWriter, request *http.Request) {
		if request.Method == http.MethodPatch {
			b.uploads(request)
		}
		next.ServeHTTP(response, request)
	})
	b.hub.server.Config.Handler = http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if status := b.hub.refusalFor(request.Method + " " + request.URL.Path); status != 0 {
			problem(response, status)
			return
		}
		routes.ServeHTTP(response, request)
	})
	sender, err := New(Options{
		Settings: config.Node{HubURL: b.hub.server.URL},
		Patience: time.Minute,
		Report:   func(Progress) {},
		Wait:     func(error) {},
		Logger:   slog.New(slog.NewTextHandler(b.logged, &slog.HandlerOptions{Level: slog.LevelDebug})),
	})
	if err != nil {
		t.Fatal(err)
	}
	sender.pause = func(ctx context.Context, _ time.Duration) error { return ctx.Err() }
	sender.ready.tailnet = b.tailnet
	sender.waits = waits{comes: never, silent: never, settles: never, soon: instantly, later: instantly, seldom: instantly}
	b.sender = sender
	t.Cleanup(b.wantSecret)
	return b
}

func (b *offerBench) wantSecret() {
	for _, key := range b.keys {
		if strings.Contains(b.logged.buffer.String(), key) {
			b.t.Error("a key of a file is in the log")
		}
	}
}

func (b *offerBench) open(response http.ResponseWriter, request *http.Request) {
	var body struct {
		Port uint16 `json:"port"`
		Size int64  `json:"sizeBytes"`
	}
	if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
		b.t.Error(err)
	}
	key := request.Header.Get("Idempotency-Key")
	b.hub.mutex.Lock()
	id, isKnown := b.hub.named[key]
	if !isKnown {
		id = uuid.New()
		b.hub.named[key] = id
	}
	b.hub.mutex.Unlock()
	b.mutex.Lock()
	defer b.mutex.Unlock()
	known := b.offers[id.String()]
	if known == nil || known.State != offerTaken {
		known = &standOffer{port: body.Port, size: body.Size, offer: offer{ID: id.String(), State: "open", FetchKey: "fetch " + uuid.NewString(), ProofKey: "proof " + uuid.NewString()}}
		b.offers[id.String()] = known
		b.keys = append(b.keys, known.FetchKey, known.ProofKey)
		b.offered <- *known
	}
	open := 0
	for _, one := range b.offers {
		if one.State == "open" {
			open++
		}
	}
	b.most = max(b.most, open)
	_ = json.NewEncoder(response).Encode(known.offer)
}

func (b *offerBench) renew(response http.ResponseWriter, request *http.Request) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	known := b.offers[request.PathValue("id")]
	if known == nil {
		problem(response, http.StatusNotFound)
		return
	}
	_ = json.NewEncoder(response).Encode(known.offer)
}

func (b *offerBench) withdraw(response http.ResponseWriter, request *http.Request) {
	b.become(request.PathValue("id"), offerClosed, nil)
	response.WriteHeader(http.StatusNoContent)
}

func (b *offerBench) become(id, state string, problem *string) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	if known := b.offers[id]; known != nil && known.State != offerTaken {
		known.State, known.Problem, known.FetchKey, known.ProofKey = state, problem, "", ""
	}
}

func (b *offerBench) stateOf(id string) string {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.offers[id].State
}

func (b *offerBench) next() standOffer {
	b.t.Helper()
	offered := <-b.offered
	until.True(b.t, "the sender keeps the file ready", func() bool { return b.isReady(offered) })
	return offered
}

func (b *offerBench) isReady(offered standOffer) bool {
	b.sender.ready.mutex.Lock()
	defer b.sender.ready.mutex.Unlock()
	file := b.sender.ready.files[offered.ID]
	return file != nil && file.fetchKey == offered.FetchKey
}

func (b *offerBench) visit(from standOffer, change func(*http.Request)) (*http.Response, error) {
	b.t.Helper()
	address := fmt.Sprintf("http://127.0.0.1:%d/api/v1/files/%s/content", from.port, from.ID)
	request, err := http.NewRequestWithContext(b.t.Context(), http.MethodGet, address, nil)
	if err != nil {
		b.t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+from.FetchKey)
	change(request)
	return (&http.Client{Timeout: time.Minute}).Do(request)
}

func (b *offerBench) ask(from standOffer, change func(*http.Request)) *http.Response {
	b.t.Helper()
	response, err := b.visit(from, change)
	if err != nil {
		b.t.Fatal(err)
	}
	return response
}

func (b *offerBench) statusOf(from standOffer) int {
	b.t.Helper()
	response, err := b.visit(from, func(*http.Request) {})
	if err != nil {
		return 0
	}
	_ = response.Body.Close()
	return response.StatusCode
}

func (b *offerBench) fetch(from standOffer, offset, count int64) []byte {
	b.t.Helper()
	response := b.ask(from, func(request *http.Request) {
		if offset > 0 {
			request.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
		}
	})
	defer func() { _ = response.Body.Close() }()
	if response.Header.Get("Upload-Receiver") != from.ProofKey {
		b.t.Fatalf("the sender answers %s and does not prove who it is", response.Status)
	}
	content, err := io.ReadAll(io.LimitReader(response.Body, count))
	if err != nil {
		b.t.Fatal(err)
	}
	return content
}

func (b *offerBench) movesWith(from standOffer) bool {
	b.t.Helper()
	ready := b.sender.ready
	ready.mutex.Lock()
	file := ready.files[from.ID]
	ready.movedAt[pocket] = past
	ready.mutex.Unlock()
	b.fetch(from, 0, from.size)
	until.True(b.t, "the sender ends the visit", func() bool {
		ready.mutex.Lock()
		defer ready.mutex.Unlock()
		return file.serving == 0
	})
	ready.mutex.Lock()
	defer ready.mutex.Unlock()
	return !ready.movedAt[pocket].Equal(past)
}

type sent struct {
	way Way
	err error
}

func (b *offerBench) send(parcel Parcel) <-chan sent {
	done := make(chan sent, 1)
	parcel.Recipient = Recipient{ID: pocket}
	go func() {
		way, err := b.sender.Send(b.t.Context(), parcel)
		done <- sent{way, err}
	}()
	return done
}

func (b *offerBench) sendFolder(count int) <-chan sent {
	b.t.Helper()
	folder := filepath.Join(b.t.TempDir(), "holiday")
	if err := os.Mkdir(folder, 0o700); err != nil {
		b.t.Fatal(err)
	}
	for index := range count {
		if err := os.WriteFile(filepath.Join(folder, fmt.Sprintf("%02d.jpg", index)), someContent(1000), 0o600); err != nil {
			b.t.Fatal(err)
		}
	}
	bundles, err := Pack([]string{folder}, Parcel{Recipient: Recipient{ID: pocket}})
	if err != nil {
		b.t.Fatal(err)
	}
	done := make(chan sent, 1)
	go func() {
		way, err := b.sender.SendBundle(b.t.Context(), bundles[0], func(int) {})
		done <- sent{way, err}
	}()
	return done
}

func (b *offerBench) take(offered standOffer) {
	b.t.Helper()
	if got := b.fetch(offered, 0, 2*offered.size); int64(len(got)) != offered.size {
		b.t.Fatalf("%d bytes arrived, want %d", len(got), offered.size)
	}
	b.become(offered.ID, offerTaken, nil)
}

func (b *offerBench) want(done <-chan sent, want Way) {
	b.t.Helper()
	if got := <-done; got.way != want || got.err != nil {
		b.t.Fatalf("Send() = %q, %v, want %q", got.way, got.err, want)
	}
}

func (b *offerBench) wantClosedPort(from standOffer) {
	b.t.Helper()
	connection, err := (&net.Dialer{}).DialContext(b.t.Context(), "tcp", fmt.Sprintf("127.0.0.1:%d", from.port))
	if err == nil {
		_ = connection.Close()
		b.t.Fatal("the port is still open")
	}
}
