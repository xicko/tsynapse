package send

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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

func (b *offerBench) ask(from standOffer, change func(*http.Request)) *http.Response {
	b.t.Helper()
	address := fmt.Sprintf("http://127.0.0.1:%d/api/v1/files/%s/content", from.port, from.ID)
	request, err := http.NewRequestWithContext(b.t.Context(), http.MethodGet, address, nil)
	if err != nil {
		b.t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+from.FetchKey)
	change(request)
	response, err := (&http.Client{Timeout: time.Minute}).Do(request)
	if err != nil {
		b.t.Fatal(err)
	}
	return response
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

func TestAPhoneFetchesAFileStraight(t *testing.T) {
	t.Parallel()
	content := someContent(300_000)
	b := newOfferBench(t)
	parcel := Parcel{Path: write(t, content)}
	done := b.send(parcel)
	offered := b.next()
	got := b.fetch(offered, 0, 100_000)
	got = append(got, b.fetch(offered, 100_000, 200_000)...)
	b.become(offered.ID, offerTaken, nil)
	b.want(done, Direct)
	if !bytes.Equal(got, content) {
		t.Fatal("something else arrived")
	}
	b.hub.wantNothing()
	b.wantClosedPort(offered)
	b.want(b.send(parcel), Earlier)
}

func TestOnlyThePhoneGetsTheFile(t *testing.T) {
	t.Parallel()
	b := newOfferBench(t)
	done := b.send(Parcel{Path: write(t, someContent(4500))})
	offered := b.next()
	refused := func(name string, status int, change func(*http.Request)) {
		t.Helper()
		response := b.ask(offered, change)
		content, err := io.ReadAll(response.Body)
		if err = errors.Join(err, response.Body.Close()); err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != status || response.Header.Get("Upload-Receiver") != "" || strings.Contains(string(content), offered.ProofKey) {
			t.Errorf("%s: %s, %v, %s", name, response.Status, response.Header, content)
		}
	}
	refused("no key", http.StatusNotFound, func(request *http.Request) { request.Header.Del("Authorization") })
	refused("another key", http.StatusNotFound, func(request *http.Request) { request.Header.Set("Authorization", "Bearer "+offered.ProofKey) })
	refused("another name", http.StatusMisdirectedRequest, func(request *http.Request) { request.Host = "desk.example.ts.net" })
	refused("another file", http.StatusNotFound, func(request *http.Request) { request.URL.Path = "/api/v1/files/" + uuid.NewString() + "/content" })
	b.tailnet.mutex.Lock()
	b.tailnet.caller = "n5"
	b.tailnet.mutex.Unlock()
	refused("another device", http.StatusNotFound, func(*http.Request) {})
	b.become(offered.ID, offerTaken, nil)
	b.want(done, Direct)
}

func TestTheHubTakesWhatThePhoneDoesNotFetch(t *testing.T) {
	t.Parallel()
	const offers = "POST /api/v1/file-offers"
	for name, one := range map[string]struct {
		before func(b *offerBench)
		phone  func(b *offerBench)
	}{
		"nobody comes":                        {before: func(b *offerBench) { b.sender.waits.comes = 0 }},
		"the hub does not let it go straight": {before: func(b *offerBench) { b.hub.refuse[offers] = http.StatusConflict }},
		"an older hub":                        {before: func(b *offerBench) { b.hub.refuse[offers] = http.StatusNotFound }},
		"the phone cannot take it": {phone: func(b *offerBench) {
			reason := "no-space"
			b.become(b.next().ID, offerClosed, &reason)
		}},
		"the hub forgot it": {phone: func(b *offerBench) {
			offered := b.next()
			b.mutex.Lock()
			defer b.mutex.Unlock()
			delete(b.offers, offered.ID)
		}},
		"it breaks in the middle": {
			before: func(b *offerBench) {
				b.sender.waits.comes, b.sender.waits.silent, b.sender.waits.settles = 0, 0, 0
				b.uploads = func(*http.Request) { <-b.broken }
			},
			phone: func(b *offerBench) {
				b.fetch(b.next(), 0, 10)
				close(b.broken)
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			content := someContent(300_000)
			b := newOfferBench(t)
			b.hub.chunk = 100_000
			if one.before != nil {
				one.before(b)
			}
			done := b.send(Parcel{Path: write(t, content)})
			if one.phone != nil {
				one.phone(b)
			}
			b.want(done, Through)
			if found := b.hub.only(); !bytes.Equal(found.content.Bytes(), content) || found.about["recipientId"] != pocket {
				t.Fatalf("the hub got %v", found.about)
			}
			for id := range b.offers {
				if state := b.stateOf(id); state != offerClosed {
					t.Fatalf("the offer is %s", state)
				}
			}
		})
	}
}

func TestAnOlderPhoneIsNotOfferedAnything(t *testing.T) {
	t.Parallel()
	b := newOfferBench(t)
	way, err := b.sender.Send(t.Context(), Parcel{Path: write(t, someContent(100)), Recipient: Recipient{ID: "n5"}})
	if way != Through || err != nil || len(b.offers) != 0 {
		t.Fatalf("Send() = %q, %v, with %d offers", way, err, len(b.offers))
	}
}

func TestAPhoneThatComesLateStopsTheUploads(t *testing.T) {
	t.Parallel()
	b := newOfferBench(t)
	b.sender.waits.comes = 0
	uploading := make(chan string, 1)
	b.uploads = func(request *http.Request) {
		uploading <- filepath.Base(request.URL.Path)
		_, _ = io.Copy(io.Discard, request.Body)
		<-request.Context().Done()
	}
	done := b.sendFolder(2)
	offered := map[string]standOffer{}
	for range 2 {
		one := b.next()
		offered[one.ID] = one
	}
	uploaded := offered[<-uploading]
	if state := b.stateOf(uploaded.ID); state != "open" {
		t.Fatalf("the offer is %s while the hub gets the file", state)
	}
	delete(offered, uploaded.ID)
	for _, other := range offered {
		b.take(other)
	}
	b.take(uploaded)
	b.want(done, Direct)
	b.hub.wantNothing()
}

func TestAChangedFileIsNotHandedOut(t *testing.T) {
	t.Parallel()
	b := newOfferBench(t)
	path := write(t, someContent(4500))
	done := b.send(Parcel{Path: path})
	offered := b.next()
	if err := os.WriteFile(path, someContent(4600), 0o600); err != nil {
		t.Fatal(err)
	}
	response := b.ask(offered, func(*http.Request) {})
	if err := response.Body.Close(); err != nil || response.StatusCode != http.StatusConflict {
		t.Fatalf("the answer is %s, %v", response.Status, err)
	}
	if got := <-done; !errors.Is(got.err, ErrChanged) || b.stateOf(offered.ID) != offerClosed {
		t.Fatalf("Send() = %q, %v", got.way, got.err)
	}
}

func TestAnOfferThatLapsedIsMadeAgain(t *testing.T) {
	t.Parallel()
	content := someContent(4500)
	b := newOfferBench(t)
	done := b.send(Parcel{Path: write(t, content)})
	first := b.next()
	b.become(first.ID, offerClosed, nil)
	second := b.next()
	got := b.fetch(second, 0, 4500)
	b.become(second.ID, offerTaken, nil)
	b.want(done, Direct)
	if first.ID != second.ID || !bytes.Equal(got, content) {
		t.Fatal("something else arrived")
	}
}

func TestAFolderGoesStraightTogether(t *testing.T) {
	t.Parallel()
	const count = 40
	b := newOfferBench(t)
	var last Progress
	b.sender.options.Report = func(progress Progress) { last = progress }
	done := b.sendFolder(count)
	for range count {
		b.take(b.next())
	}
	b.want(done, Direct)
	b.hub.wantNothing()
	if last.Done != last.Size || last.Size != count*1000 {
		t.Fatalf("the last progress is %+v", last)
	}
	if b.most > mostOffered {
		t.Fatalf("%d files were offered at once", b.most)
	}
}
