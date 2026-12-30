package node

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httperror"
	"github.com/xicko/tsynapse/server/internal/identity"
)

type fakeTailnet struct {
	own     string
	devices map[string]string
	err     error
}

func (f fakeTailnet) Addresses(context.Context) ([]netip.Addr, error) {
	if f.own == "" {
		return nil, f.err
	}
	return []netip.Addr{netip.MustParseAddr(f.own)}, f.err
}

func (f fakeTailnet) Resolve(_ context.Context, remoteAddress string) (identity.Caller, error) {
	device, found := f.devices[remoteAddress]
	if !found {
		return identity.Caller{}, identity.ErrUnknownPeer
	}
	return identity.Caller{DeviceID: device}, nil
}

func tcp(t *testing.T, address string) net.Addr {
	t.Helper()
	return net.TCPAddrFromAddrPort(netip.MustParseAddrPort(address))
}

func TestTheHubMustBeOnTheTailnet(t *testing.T) {
	t.Parallel()
	away := errors.New("tailscale is not running")
	tailnet := fakeTailnet{own: "100.64.0.5", devices: map[string]string{"100.64.0.9:7420": "nHUB1CNTRL"}}
	for name, test := range map[string]struct {
		local, remote string
		pinned        string
		tailnet       fakeTailnet
		want, refusal string
	}{
		"the hub":                       {"100.64.0.5:50000", "100.64.0.9:7420", "", tailnet, "nHUB1CNTRL", ""},
		"the hub that was agreed to":    {"100.64.0.5:50000", "100.64.0.9:7420", "nHUB1CNTRL", tailnet, "nHUB1CNTRL", ""},
		"this computer":                 {"127.0.0.1:50000", "127.0.0.1:7420", "", fakeTailnet{err: away}, thisComputer, ""},
		"this computer over IPv6":       {"[::1]:50000", "[::1]:7420", thisComputer, fakeTailnet{err: away}, thisComputer, ""},
		"another device":                {"100.64.0.5:50000", "100.64.0.9:7420", "nOLD2CNTRL", tailnet, "", "another computer"},
		"a device in place of this one": {"100.64.0.5:50000", "100.64.0.9:7420", thisComputer, tailnet, "", "another computer"},
		"this one in place of a device": {"127.0.0.1:50000", "127.0.0.1:7420", "nHUB1CNTRL", tailnet, "", "another computer"},
		"a local network":               {"192.0.2.5:50000", "192.0.2.9:7420", "", tailnet, "", "not reached through Tailscale"},
		"a tailnet address elsewhere":   {"192.0.2.5:50000", "100.64.0.9:7420", "", tailnet, "", "not reached through Tailscale"},
		"an address without a device":   {"100.64.0.5:50000", "100.64.0.8:7420", "", tailnet, "", "not a device on the tailnet"},
		"a stopped Tailscale":           {"100.64.0.5:50000", "100.64.0.9:7420", "", fakeTailnet{own: "100.64.0.5", err: away}, "", away.Error()},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			device, err := dialer{device: test.pinned, tailnet: test.tailnet}.recognize(t.Context(), tcp(t, test.local), tcp(t, test.remote))
			if device != test.want {
				t.Errorf("recognized %q, want %q", device, test.want)
			}
			if (err == nil) != (test.refusal == "") || (err != nil && !strings.Contains(err.Error(), test.refusal)) {
				t.Errorf("error = %v, want %q", err, test.refusal)
			}
		})
	}
}

func newNode(t *testing.T, settings config.Node, output *bytes.Buffer) *Node {
	t.Helper()
	node, err := New(t.Context(), settings, nil, slog.New(slog.NewJSONHandler(output, nil)))
	if err != nil {
		t.Fatal(err)
	}
	return node
}

func TestAnotherComputerNeverHearsFromTheNode(t *testing.T) {
	t.Parallel()
	var requests atomic.Int32
	impostor := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { requests.Add(1) }))
	defer impostor.Close()
	settings := config.Node{HubURL: impostor.URL, HubDevice: "nHUB1CNTRL"}
	if err := newNode(t, settings, &bytes.Buffer{}).connect(t.Context()); !errors.Is(err, errAnotherDevice) {
		t.Fatalf("connect() = %v, want %v", err, errAnotherDevice)
	}
	if requests.Load() != 0 {
		t.Fatalf("the impostor got %d requests", requests.Load())
	}
}

func TestTheHubCannotSendTheNodeElsewhere(t *testing.T) {
	t.Parallel()
	var elsewhere atomic.Int32
	hub := http.NewServeMux()
	hub.Handle("/api/v1/nodes/link", http.RedirectHandler("/private", http.StatusFound))
	hub.HandleFunc("/private", func(http.ResponseWriter, *http.Request) { elsewhere.Add(1) })
	server := httptest.NewServer(hub)
	defer server.Close()
	err := newNode(t, config.Node{HubURL: server.URL}, &bytes.Buffer{}).connect(t.Context())
	if err == nil || !strings.Contains(err.Error(), "302") {
		t.Fatalf("connect() = %v, want the refused redirect", err)
	}
	if elsewhere.Load() != 0 {
		t.Fatal("the node followed the redirect")
	}
}

func TestARefusedLoginIsNamedInTheLog(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		kind string
		want bool
	}{"a refused login": {core.LoginRefused, true}, "another refusal": {core.NoAccess, false}} {
		hub := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
			httperror.WriteAs(response, core.ProblemType(test.kind), http.StatusForbidden, "No")
		}))
		defer hub.Close()
		if err := newNode(t, config.Node{HubURL: hub.URL}, &bytes.Buffer{}).connect(t.Context()); errors.Is(err, errLoginRefused) != test.want {
			t.Errorf("%s gives %v", name, err)
		}
	}
}

func TestTheReasonForALostLinkIsNotACallThatItTookAlong(t *testing.T) {
	t.Parallel()
	hub := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			t.Error(err)
			return
		}
		_, _, _ = connection.Read(request.Context())
		_ = connection.CloseNow()
	}))
	defer hub.Close()
	node := newNode(t, config.Node{HubURL: hub.URL}, &bytes.Buffer{})
	for range 20 {
		if err := node.connect(t.Context()); err == nil || !strings.HasPrefix(err.Error(), "read from the link: ") {
			t.Fatalf("connect() = %v, want the end of the link", err)
		}
	}
}

type endingWriter struct {
	bytes.Buffer
	end func()
}

func (w *endingWriter) Write(line []byte) (int, error) {
	defer w.end()
	return w.Buffer.Write(line)
}

func TestTheReasonForALostLinkIsShort(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	output := endingWriter{end: cancel}
	KeepLinked(ctx, &fakeNetwork{}, slog.New(slog.NewJSONHandler(&output, nil)), func(context.Context) error {
		return errors.New(strings.Repeat("ө", 1<<20))
	})
	var entry struct{ Reason string }
	if err := json.Unmarshal(output.Bytes(), &entry); err != nil {
		t.Fatal(err)
	}
	if length := len([]rune(entry.Reason)); length != longestReason {
		t.Fatalf("the reason has %d characters, want %d", length, longestReason)
	}
}

func TestTheConfiguredTailscaleSocketIsTheOneAsked(t *testing.T) {
	t.Chdir(t.TempDir())
	const socket = "tailscaled.sock"
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(response, `{"BackendState":"Running","TailscaleIPs":["100.64.0.5"]}`)
	})}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { _ = server.Close() })

	tailnet := identity.NewTailscale(tailnetClient(config.Node{TailscaleSocket: socket}))
	if own, err := tailnet.HasAddress(t.Context(), netip.MustParseAddr("100.64.0.5")); err != nil || !own {
		t.Fatalf("HasAddress() = %v, %v, want the answer of the configured one", own, err)
	}
}
