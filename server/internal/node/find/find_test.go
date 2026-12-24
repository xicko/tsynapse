package find

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"tailscale.com/ipn/ipnstate"
	"tailscale.com/tailcfg"
	"tailscale.com/types/key"
	"tailscale.com/types/views"
)

const (
	owner    tailcfg.UserID = 1
	patience                = 30 * time.Second
)

type fakeTailnet struct {
	status *ipnstate.Status
	err    error
}

func (f fakeTailnet) Status(context.Context) (*ipnstate.Status, error) { return f.status, f.err }

func overIPv6(address string) string {
	return "fd7a:115c:a1e0::" + address[strings.LastIndex(address, ".")+1:]
}

func device(name, address string) *ipnstate.PeerStatus {
	return &ipnstate.PeerStatus{
		ID: tailcfg.StableNodeID(name), DNSName: name + ".example.ts.net.", UserID: owner, Online: true,
		TailscaleIPs: []netip.Addr{netip.MustParseAddr(overIPv6(address)), netip.MustParseAddr(address)},
	}
}

func tailnetOf(self *ipnstate.PeerStatus, others ...*ipnstate.PeerStatus) fakeTailnet {
	peers := map[key.NodePublic]*ipnstate.PeerStatus{}
	for _, other := range others {
		peers[key.NewNode().Public()] = other
	}
	return fakeTailnet{status: &ipnstate.Status{Self: self, Peer: peers}}
}

func finderFor(t *testing.T, tailnet Tailnet, answers map[string]http.HandlerFunc) Finder {
	finder := New(tailnet)
	finder.client.Timeout = patience
	finder.client.Transport = &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil || port != usualPort {
			t.Errorf("asked %s, want port %s", address, usualPort)
		}
		answer, runs := answers[host]
		if !runs {
			return nil, errors.New("refused")
		}
		server := httptest.NewServer(answer)
		t.Cleanup(server.Close)
		target, err := url.Parse(server.URL)
		if err != nil {
			return nil, err
		}
		return (&net.Dialer{}).DialContext(ctx, network, target.Host)
	}}
	return finder
}

func hub(response http.ResponseWriter, request *http.Request) {
	if request.URL.Path != "/api/v1/settings" {
		http.NotFound(response, request)
		return
	}
	_, _ = response.Write([]byte(`{"alertsEnabled":false,"wakeEnabled":true}`))
}

func TestFindsTheHubsAmongTheOwnersDevices(t *testing.T) {
	away := device("away", "100.64.0.3")
	away.Online = false
	stranger := device("stranger", "100.64.0.4")
	stranger.UserID = 2
	shared := device("shared", "100.64.0.5")
	shared.ShareeNode = true
	tagged := device("server", "100.64.0.6")
	tagged.UserID = 3
	tags := views.SliceOf([]string{"tag:server"})
	tagged.Tags = &tags
	other := device("other", "100.64.0.8")
	refuses := device("refuses", "100.64.0.9")
	moved := device("moved", "100.64.0.10")

	tailnet := tailnetOf(device("desk", "100.64.0.1"), device("attic", "100.64.0.2"), away, stranger, shared, tagged, other, refuses, moved)
	finder := finderFor(t, tailnet, map[string]http.HandlerFunc{
		"100.64.0.1": hub,
		"100.64.0.3": hub,
		"100.64.0.4": hub,
		"100.64.0.5": hub,
		"100.64.0.6": hub,
		"100.64.0.8": func(response http.ResponseWriter, _ *http.Request) { _, _ = response.Write([]byte("<html>")) },
		"100.64.0.9": func(response http.ResponseWriter, _ *http.Request) { response.WriteHeader(http.StatusForbidden) },
		"100.64.0.10": func(response http.ResponseWriter, request *http.Request) {
			http.Redirect(response, request, "http://100.64.0.1:7420/api/v1/settings", http.StatusFound)
		},
	})
	found, err := finder.Hubs(t.Context())
	want := []Hub{{Name: "desk", Address: "http://100.64.0.1:7420"}, {Name: "server", Address: "http://100.64.0.6:7420"}}
	if err != nil || !reflect.DeepEqual(found, want) {
		t.Fatalf("found %+v, %v, want %+v", found, err, want)
	}
}

func TestAHubIsNamedOnceWithAnAddressThatAnswers(t *testing.T) {
	tailnet := tailnetOf(device("desk", "100.64.0.1"), device("server", "100.64.0.6"), device("server", "100.64.0.7"))
	for _, peer := range tailnet.status.Peer {
		peer.ID += tailcfg.StableNodeID(peer.TailscaleIPs[1].String())
	}
	finder := finderFor(t, tailnet, map[string]http.HandlerFunc{
		"100.64.0.1":           hub,
		overIPv6("100.64.0.1"): hub,
		overIPv6("100.64.0.6"): hub,
		"100.64.0.7":           hub,
	})
	found, err := finder.Hubs(t.Context())
	want := []Hub{
		{Name: "desk", Address: "http://100.64.0.1:7420"},
		{Name: "server", Address: "http://[fd7a:115c:a1e0::6]:7420"},
		{Name: "server", Address: "http://100.64.0.7:7420"},
	}
	if err != nil || !reflect.DeepEqual(found, want) {
		t.Fatalf("found %+v, %v, want %+v", found, err, want)
	}
}

func TestADeviceThatNeverAnswersIsLeftOut(t *testing.T) {
	released := make(chan struct{})
	defer close(released)
	finder := finderFor(t, tailnetOf(device("silent", "100.64.0.7")), map[string]http.HandlerFunc{
		"100.64.0.7": func(http.ResponseWriter, *http.Request) { <-released },
	})
	finder.client.Timeout = 200 * time.Millisecond
	if found, err := finder.Hubs(t.Context()); err != nil || len(found) != 0 {
		t.Fatalf("found %+v, %v, want an empty list", found, err)
	}
}

func TestFindsNothingWithoutAHub(t *testing.T) {
	found, err := finderFor(t, tailnetOf(device("desk", "100.64.0.1")), nil).Hubs(t.Context())
	if err != nil || found == nil || len(found) != 0 {
		t.Fatalf("found %+v, %v, want an empty list", found, err)
	}
}

func TestSaysThatTailscaleIsNotConnected(t *testing.T) {
	off := device("desk", "100.64.0.1")
	off.Online = false
	if _, err := finderFor(t, tailnetOf(off), nil).Hubs(t.Context()); !errors.Is(err, ErrNotConnected) {
		t.Fatalf("error = %v, want %v", err, ErrNotConnected)
	}
	gone := errors.New("no daemon")
	if _, err := finderFor(t, fakeTailnet{err: gone}, nil).Hubs(t.Context()); !errors.Is(err, gone) {
		t.Fatalf("error = %v, want %v", err, gone)
	}
}
