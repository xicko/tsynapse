package hub

import (
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
)

type listenerAt string

func (l listenerAt) Accept() (net.Conn, error) { return nil, net.ErrClosed }
func (l listenerAt) Close() error              { return nil }
func (l listenerAt) Addr() net.Addr {
	address, _ := net.ResolveTCPAddr("tcp", string(l))
	return address
}

func TestTheHubNamesOnlyAddressesThatOtherDevicesReach(t *testing.T) {
	hub := &Hub{}
	if named := hub.addresses(); named == nil || len(named) != 0 {
		t.Fatalf("before it listens it names %#v, want an empty list", named)
	}
	names := []string{"hub.example.ts.net", "hub", "100.64.0.1"}
	inTailnet := []net.Listener{listenerAt("100.64.0.1:7420"), listenerAt("[fd7a:115c:a1e0::1]:7420"), listenerAt("127.0.0.1:7420"), listenerAt("192.0.2.1:7420")}
	numbers := []string{"http://100.64.0.1:7420", "http://[fd7a:115c:a1e0::1]:7420"}
	for _, test := range []struct {
		listeners []net.Listener
		names     []string
		want      []string
	}{
		{inTailnet, names, append(slices.Clone(numbers), "http://hub.example.ts.net:7420")},
		{inTailnet, nil, numbers},
		{inTailnet, []string{"", "", "100.64.0.1"}, numbers},
		{[]net.Listener{listenerAt("127.0.0.1:7420")}, names, []string{}},
	} {
		hub.answerAt(test.listeners, test.names)
		if named := hub.addresses(); !slices.Equal(named, test.want) {
			t.Errorf("addresses() = %q, want %q", named, test.want)
		}
	}
}

func TestAPageOfTheHubMayCallItAtItsOtherAddress(t *testing.T) {
	names := []string{"hub.example.ts.net", "hub", "100.64.0.1", "fd7a:115c:a1e0::1"}
	handler, _ := httpx.NewRouter(httpx.Options{
		Version:        "test",
		Logger:         slog.New(slog.DiscardHandler),
		Resolver:       identity.Fixed{Caller: identity.Caller{Login: "me@example.com"}},
		Policy:         identity.Policy{Logins: []string{"me@example.com"}},
		AllowedHosts:   names,
		AllowedOrigins: ownOrigins(names, "tailscale:7420"),
		Web:            http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
	})
	for origin, want := range map[string]int{
		"http://100.64.0.1:7420":          http.StatusOK,
		"http://hub.example.ts.net:7420":  http.StatusOK,
		"http://hub:7420":                 http.StatusOK,
		"http://100.64.0.1":               http.StatusForbidden,
		"http://100.64.0.1:7421":          http.StatusForbidden,
		"https://hub:7420":                http.StatusForbidden,
		"http://100.64.0.2:7420":          http.StatusForbidden,
		"http://hub.example.ts.net.evil":  http.StatusForbidden,
		"http://[fd7a:115c:a1e0::2]:7420": http.StatusForbidden,
	} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		request.Host = "[fd7a:115c:a1e0::1]:7420"
		request.Header.Set("Origin", origin)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Code != want {
			t.Errorf("a page of %s gets %d, want %d", origin, recorder.Code, want)
		}
	}
	if origins := ownOrigins([]string{"hub", "fd7a:115c:a1e0::1", ""}, "tailscale:80"); !slices.Equal(origins, []string{"http://hub", "http://[fd7a:115c:a1e0::1]"}) {
		t.Errorf("a browser leaves the usual port out, ownOrigins() = %q", origins)
	}
}
