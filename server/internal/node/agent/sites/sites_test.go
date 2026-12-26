package sites

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const phone, laptop = "nPHONE", "nLAPTOP"

var here = netip.MustParseAddr("127.0.0.1")

type fakeTailnet struct{ caller atomic.Value }

func (f *fakeTailnet) Resolve(context.Context, string) (identity.Caller, error) {
	device, _ := f.caller.Load().(string)
	if device == "" {
		return identity.Caller{}, identity.ErrUnknownPeer
	}
	return identity.Caller{DeviceID: device}, nil
}

func (f *fakeTailnet) HasAddress(_ context.Context, address netip.Addr) (bool, error) {
	return address == here, nil
}

type bench struct {
	t       *testing.T
	tailnet *fakeTailnet
	keeper  *Keeper
	served  *httptest.Server
	place   netip.AddrPort
	isGone  atomic.Bool
}

func newBench(t *testing.T, page http.Handler) *bench {
	t.Helper()
	b := &bench{t: t, tailnet: &fakeTailnet{}, served: httptest.NewServer(page)}
	b.tailnet.caller.Store(phone)
	b.keeper = NewKeeper(b.tailnet, slog.New(slog.DiscardHandler))
	b.place = netip.MustParseAddrPort(b.served.Listener.Addr().String())
	t.Cleanup(b.served.Close)
	t.Cleanup(b.keeper.Shut)
	return b
}

func (b *bench) places(context.Context) ([]netip.AddrPort, error) {
	if b.isGone.Load() {
		return nil, nil
	}
	return []netip.AddrPort{b.place}, nil
}

func (b *bench) wish() Wish {
	return Wish{SessionID: "one", Port: b.place.Port(), DeviceID: phone, Address: here, Path: "/start?a=1#part", Places: b.places}
}

func (b *bench) open(wish Wish) string {
	b.t.Helper()
	address, err := b.keeper.Open(b.t.Context(), wish)
	if err != nil {
		b.t.Fatal(err)
	}
	return address
}

func browser(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Client{Jar: jar, Transport: &http.Transport{}, Timeout: 10 * time.Second}
}

func ask(t *testing.T, client *http.Client, address string, headers ...string) (*http.Response, string) {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, address, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	for index := 0; index < len(headers); index += 2 {
		request.Header.Set(headers[index], headers[index+1])
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err.Error()
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response, string(body)
}

func originOf(t *testing.T, address string) string {
	t.Helper()
	parsed, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	return parsed.Scheme + "://" + parsed.Host
}

func TestOnlyTheInvitedDeviceSeesTheRunningPage(t *testing.T) {
	t.Parallel()
	large := bytes.Repeat([]byte("0123456789abcdef"), 1<<20)
	var seen atomic.Pointer[http.Request]
	pages := http.NewServeMux()
	pages.HandleFunc("/start", func(response http.ResponseWriter, request *http.Request) {
		seen.Store(request)
		http.SetCookie(response, &http.Cookie{Name: "theme", Value: "dark"})
		_, _ = io.WriteString(response, "the start page")
	})
	pages.HandleFunc("/large", func(response http.ResponseWriter, _ *http.Request) { _, _ = response.Write(large) })
	pages.HandleFunc("/away", func(response http.ResponseWriter, request *http.Request) {
		response.Header().Set("Location", "http://"+request.Host+"/start")
		response.WriteHeader(http.StatusFound)
	})
	b := newBench(t, pages)
	address := b.open(b.wish())
	client, own := browser(t), originOf(t, address)

	response, body := ask(t, client, address)
	if response == nil || body != "the start page" || response.Request.URL.RequestURI() != "/start?a=1" {
		t.Fatalf("the page is %q", body)
	}
	ask(t, client, own+"/start", "Origin", own, "Referer", own+"/start")
	local := strings.Replace(b.served.URL, "127.0.0.1", "localhost", 1)
	if got := seen.Load(); "http://"+got.Host != local || got.Header.Get("Origin") != local || got.Header.Get("Referer") != local+"/start" || got.Header.Get("Cookie") != "theme=dark" {
		t.Fatalf("the page was asked as %s with %v", got.Host, got.Header)
	}
	if _, body := ask(t, client, own+"/large"); body != string(large) {
		t.Fatalf("a large file arrives with %d bytes", len(body))
	}
	if response, body := ask(t, client, own+"/away"); body != "the start page" || response.Request.URL.Host != strings.TrimPrefix(own, "http://") {
		t.Fatalf("a page that moved is %q", body)
	}

	for name, refused := range map[string]string{"without the invitation": own + "/start", "with a wrong invitation": own + entrance + "guessed/0"} {
		if response, _ := ask(t, browser(t), refused); response == nil || response.StatusCode != http.StatusForbidden {
			t.Errorf("%s: %+v", name, response)
		}
	}
	for _, stranger := range []string{laptop, ""} {
		b.tailnet.caller.Store(stranger)
		if response, said := ask(t, browser(t), address); response != nil {
			t.Errorf("%q got an answer: %+v, %s", stranger, response, said)
		}
	}
}

func TestChangesReachThePageThroughASocket(t *testing.T) {
	t.Parallel()
	b := newBench(t, http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			return
		}
		_ = connection.Write(request.Context(), websocket.MessageText, []byte("changed"))
		_, _, _ = connection.Read(request.Context())
	}))
	address := b.open(b.wish())
	client, own := browser(t), originOf(t, address)
	ask(t, client, address)
	client.Timeout = 0
	dial := func(origin string) (*websocket.Conn, error) {
		connection, response, err := websocket.Dial(t.Context(), own+"/", &websocket.DialOptions{HTTPClient: client, HTTPHeader: http.Header{"Origin": {origin}}})
		if response != nil && response.Body != nil {
			_ = response.Body.Close()
		}
		return connection, err
	}
	if _, err := dial("http://elsewhere.test"); err == nil {
		t.Fatal("another website opened the socket")
	}
	connection, err := dial(own)
	if err != nil {
		t.Fatal(err)
	}
	if _, said, err := connection.Read(t.Context()); err != nil || string(said) != "changed" {
		t.Fatalf("the socket says %q, %v", said, err)
	}
	if !b.keeper.IsLookedAt("one", time.Second) || b.keeper.IsLookedAt("two", time.Hour) {
		t.Fatal("what was just asked for does not count as looking")
	}
	b.keeper.CloseSession("one")
	if _, _, err := connection.Read(t.Context()); err == nil {
		t.Fatal("the socket outlived its session")
	}
}

func TestThePortOfAnotherProgramIsNeverShown(t *testing.T) {
	t.Parallel()
	var asked atomic.Int64
	b := newBench(t, http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		asked.Add(1)
		response.Header().Set("Connection", "close")
	}))
	address := b.open(b.wish())
	client := browser(t)
	ask(t, client, address)
	b.isGone.Store(true)
	before := asked.Load()
	if response, body := ask(t, client, originOf(t, address)+"/"); response == nil || response.StatusCode != http.StatusBadGateway || strings.TrimSpace(body) != notRunning {
		t.Fatalf("a port that changed hands answers %q", body)
	}
	if asked.Load() != before {
		t.Fatal("the other program was asked")
	}
	if _, err := b.keeper.Open(t.Context(), b.wish()); !errors.Is(err, errNotServed) {
		t.Fatalf("a door to another program opened: %v", err)
	}
}

func TestADoorClosesByItself(t *testing.T) {
	t.Parallel()
	b := newBench(t, http.NotFoundHandler())
	b.keeper.idle = 50 * time.Millisecond
	address := b.open(b.wish())
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if len(b.keeper.OpenPorts("one", phone)) == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the door stays open")
		}
	}
	if connection, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", strings.TrimPrefix(originOf(t, address), "http://")); err == nil {
		_ = connection.Close()
		t.Fatal("somebody still listens")
	}
}

func TestThereAreOnlySoManyDoors(t *testing.T) {
	t.Parallel()
	b := newBench(t, http.NotFoundHandler())
	wish := b.wish()
	first := b.open(wish)
	if again := b.open(wish); again != first {
		t.Fatalf("the same wish opened %s and %s", first, again)
	}
	for _, device := range []string{"a", "b", "c", "d", "e"} {
		wish.DeviceID = device
		b.open(wish)
	}
	if len(b.keeper.doors) != mostDoors || len(b.keeper.OpenPorts("one", phone)) != 0 {
		t.Fatalf("%d doors are open", len(b.keeper.doors))
	}
	b.keeper.Close("one", wish.Port)
	if len(b.keeper.doors) != 0 {
		t.Fatal("the owner closed the page, and a door stays open")
	}
	b.keeper.Shut()
	if _, err := b.keeper.Open(t.Context(), wish); !errors.Is(err, errStopping) {
		t.Fatalf("a computer that stops opens a door: %v", err)
	}
}

func TestWhereAPageOpens(t *testing.T) {
	t.Parallel()
	b := newBench(t, http.NotFoundHandler())
	wish := b.wish()
	wish.Address = netip.Addr{}
	if got, want := b.open(wish), strings.Replace(b.served.URL, "127.0.0.1", "localhost", 1)+"/start?a=1#part"; got != want {
		t.Errorf("on the same computer it opens at %s, want %s", got, want)
	}
	wish.Address = netip.MustParseAddr("192.0.2.1")
	if _, err := b.keeper.Open(t.Context(), wish); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Errorf("an address of another computer was taken: %v", err)
	}
	for written, want := range map[string]string{
		"": "/", "/": "/", "/a b": "/a%20b", "/a?b=c#d": "/a?b=c#d", "a": "/", "//elsewhere.test/a": "/a",
		"http://elsewhere.test/a": "/a", "javascript:alert(1)": "/", "/%zz": "/", "/" + strings.Repeat("a", pathLimit): "/",
	} {
		if got := localPath(written); got != want {
			t.Errorf("%q leads to %q, want %q", written, got, want)
		}
	}
}

func TestAnotherPageOfTheSameComputerGetsNothingDone(t *testing.T) {
	t.Parallel()
	var asked atomic.Int64
	b := newBench(t, http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet {
			asked.Add(1)
		}
		response.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
		response.Header().Set("Content-Security-Policy", "default-src *")
	}))
	client := browser(t)
	own := originOf(t, b.open(b.wish()))
	response, _ := ask(t, client, b.open(b.wish()))
	if response == nil || response.StatusCode != http.StatusOK {
		t.Fatalf("the own page answers %+v", response)
	}
	if got := response.Header.Values("Cross-Origin-Resource-Policy"); !slices.Equal(got, []string{"same-origin"}) {
		t.Errorf("others may read it: %q", got)
	}
	if got := response.Header.Values("Content-Security-Policy"); !slices.Equal(got, []string{"default-src *", "frame-ancestors 'self'"}) {
		t.Errorf("others may frame it: %q", got)
	}
	send := func(origins ...string) int {
		t.Helper()
		request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, own+"/buy", strings.NewReader("all"))
		if err != nil {
			t.Fatal(err)
		}
		request.Header["Origin"] = origins
		response, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
		return response.StatusCode
	}
	for _, foreign := range [][]string{{"http://127.0.0.1:1"}, {"null"}, {""}, {own, "http://127.0.0.1:1"}, {strings.Replace(own, "http:", "https:", 1)}} {
		if status := send(foreign...); status != http.StatusForbidden {
			t.Errorf("a page of %q was answered with %d", foreign, status)
		}
	}
	if asked.Load() != 0 {
		t.Fatal("another page reached the program")
	}
	if status := send(own); status != http.StatusOK || asked.Load() != 1 {
		t.Fatalf("the own page was answered with %d", status)
	}
}

func TestTheProgramSeesOnlyItsOwnCookies(t *testing.T) {
	t.Parallel()
	seen := make(chan string, 1)
	b := newBench(t, http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/login" {
			response.Header().Add("Set-Cookie", `session=mine; Path=/; HttpOnly`)
			response.Header().Add("Set-Cookie", `choice={"size":"big"}; Path=/`)
		}
		seen <- request.Header.Get("Cookie")
	}))
	wish := b.wish()
	wish.Path = "/login"
	client := browser(t)
	for round := range 2 {
		address := b.open(wish)
		ask(t, client, address)
		if first := <-seen; round == 0 && first != "" {
			t.Fatalf("at first the program saw %q", first)
		}
		ask(t, client, originOf(t, address)+"/", "Cookie", `session=of another service; other=1; choice={"size":"big"}; choice={"size":"small"}`)
		if got := <-seen; got != `choice={"size":"big"}; session=mine` {
			t.Fatalf("round %d: the program saw %q", round, got)
		}
		b.keeper.Close("one", wish.Port)
	}
	b.keeper.CloseSession("one")
	if len(b.keeper.cookies) != 0 {
		t.Fatal("the cookies outlived their session")
	}
}

func TestAForgottenTabKeepsNoDoorOpen(t *testing.T) {
	t.Parallel()
	b := newBench(t, http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Upgrade") == "" {
			return
		}
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			return
		}
		defer func() { _ = connection.CloseNow() }()
		for connection.Write(request.Context(), websocket.MessageText, []byte("still here")) == nil {
			time.Sleep(20 * time.Millisecond)
		}
	}))
	b.keeper.idle = 500 * time.Millisecond
	address := b.open(b.wish())
	client, own := browser(t), originOf(t, address)
	ask(t, client, address)
	client.Timeout = 0
	connection, response, err := websocket.Dial(t.Context(), own+"/", &websocket.DialOptions{HTTPClient: client, HTTPHeader: http.Header{"Origin": {own}}})
	if response != nil && response.Body != nil {
		_ = response.Body.Close()
	}
	if err != nil {
		t.Fatal(err)
	}
	limited, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	for err == nil {
		_, _, err = connection.Read(limited)
	}
	if limited.Err() != nil || b.keeper.IsLookedAt("one", time.Hour) {
		t.Fatal("an open socket keeps the door open")
	}
}

func TestADoorClosesAtLastAlsoWhenItIsUsed(t *testing.T) {
	t.Parallel()
	b := newBench(t, http.NotFoundHandler())
	b.keeper.longest = 300 * time.Millisecond
	address, client := b.open(b.wish()), browser(t)
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if response, _ := ask(t, client, address); response == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("a tab that asks again and again keeps the door open")
		}
	}
}

func TestStrangersTakeNoPlaceAtTheDoor(t *testing.T) {
	t.Parallel()
	b := newBench(t, http.NotFoundHandler())
	address := b.open(b.wish())
	b.tailnet.caller.Store(laptop)
	for range mostConnections {
		silent, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", strings.TrimPrefix(originOf(t, address), "http://"))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = silent.Close() }()
		_ = silent.SetReadDeadline(time.Now().Add(headerTimeout / 2))
		if _, err := silent.Read(make([]byte, 1)); err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
			t.Fatalf("a stranger may stay: %v", err)
		}
	}
	b.tailnet.caller.Store(phone)
	if response, said := ask(t, browser(t), address); response == nil {
		t.Fatalf("the owner does not get in: %s", said)
	}
}

func TestNoDoorOpensAfterTheEndOfItsSession(t *testing.T) {
	t.Parallel()
	b := newBench(t, http.NotFoundHandler())
	ended := make(chan struct{})
	wish := b.wish()
	wish.Ended = ended
	wish.Places = func(ctx context.Context) ([]netip.AddrPort, error) {
		close(ended)
		b.keeper.CloseSession(wish.SessionID)
		return b.places(ctx)
	}
	if _, err := b.keeper.Open(t.Context(), wish); !errors.Is(err, errNotServed) || len(b.keeper.doors) != 0 || len(b.keeper.cookies) != 0 {
		t.Fatalf("%d doors are open: %v", len(b.keeper.doors), err)
	}
}

func TestADoorKeepsOnlySoManyPaths(t *testing.T) {
	t.Parallel()
	var got atomic.Value
	b := newBench(t, http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) { got.Store(request.URL.Path) }))
	wish, client := b.wish(), browser(t)
	for number := range 3 * mostPaths {
		wish.Path = "/" + strconv.Itoa(number)
		address := b.open(wish)
		if number%mostPaths > 1 {
			continue
		}
		if ask(t, client, address); got.Load() != wish.Path {
			t.Fatalf("%s leads to %v", wish.Path, got.Load())
		}
	}
	for _, opened := range b.keeper.doors {
		if len(opened.paths) != mostPaths {
			t.Fatalf("the door keeps %d paths", len(opened.paths))
		}
	}
}

func TestWhichAddressesATextNames(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]bool{
		"It runs on http://localhost:5173/.":                    true,
		"  Local:   http://localhost:\x1b[1m5173\x1b[22m/":      true,
		"Serving HTTP on 0.0.0.0 port 1 (http://0.0.0.0:5173/)": true,
		"\x1b[36mlocalhost:5173\x1b[39m":                        true,
		"`localhost:5173`":                                      true,
		"http://[::1]:5173":                                     true,
		"localhost:51730":                                       false,
		"postgres://me:secret@localhost:5173/app":               false,
		"https://localhost:5173":                                false,
		"http://localhost.example.com:5173":                     false,
		"notlocalhost:5173":                                     false,
		"port 5173":                                             false,
	} {
		var named Named
		named.Read(text)
		places := []netip.AddrPort{netip.MustParseAddrPort("127.0.0.1:5173"), netip.MustParseAddrPort("[::1]:5173"), netip.MustParseAddrPort("127.0.0.1:80")}
		if ports := named.PortsOf(places); (len(ports) == 1 && ports[0] == 5173) != want || len(ports) > 1 {
			t.Errorf("%q names %v", text, ports)
		}
	}
}
