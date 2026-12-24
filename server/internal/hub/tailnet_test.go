package hub

import (
	"bytes"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
)

const tailscaleSocket = "tailscaled.sock"

func answerAsTailscale(t *testing.T, status string) config.Hub {
	t.Helper()
	t.Chdir(t.TempDir())
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "unix", tailscaleSocket)
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(response, status)
	})}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { _ = server.Close() })
	return config.Hub{TailscaleSocket: tailscaleSocket, Listen: "tailscale:7420"}
}

func TestTheConfiguredTailscaleSocketIsTheOneAsked(t *testing.T) {
	settings := answerAsTailscale(t, `{"BackendState":"TheConfiguredOne"}`)
	status, err := tailnetClient(settings).Status(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if status.BackendState != "TheConfiguredOne" {
		t.Fatalf("another tailscale answered: %s", status.BackendState)
	}
}

func TestTheHubListensOnItsOwnTailnetAddress(t *testing.T) {
	for name, test := range map[string]struct {
		status  string
		want    []string
		problem string
	}{
		"both kinds":    {`{"Self":{"TailscaleIPs":["fd7a:115c:a1e0::1","100.64.0.1"]}}`, []string{"100.64.0.1:7420", "[fd7a:115c:a1e0::1]:7420"}, ""},
		"only IPv6":     {`{"Self":{"TailscaleIPs":["fd7a:115c:a1e0::1"]}}`, []string{"[fd7a:115c:a1e0::1]:7420"}, ""},
		"not connected": {`{"Self":{}}`, nil, "is it connected?"},
		"not signed in": {`{}`, nil, "not signed in"},
	} {
		t.Run(name, func(t *testing.T) {
			settings := answerAsTailscale(t, test.status)
			addresses, err := listenAddresses(t.Context(), settings, tailnetClient(settings))
			if !slices.Equal(addresses, test.want) {
				t.Fatalf("listenAddresses() = %q, %v, want %q", addresses, err, test.want)
			}
			if test.problem != "" && (err == nil || !strings.Contains(err.Error(), test.problem)) {
				t.Fatalf("error = %v, want %q", err, test.problem)
			}
		})
	}
}

func TestAConfiguredAddressNeedsNoTailscale(t *testing.T) {
	t.Chdir(t.TempDir())
	settings := config.Hub{TailscaleSocket: "nobody.sock", Listen: "127.0.0.1:7420"}
	if addresses, err := listenAddresses(t.Context(), settings, tailnetClient(settings)); err != nil || !slices.Equal(addresses, []string{settings.Listen}) {
		t.Fatalf("listenAddresses() = %q, %v", addresses, err)
	}
}

func TestTheHubAnswersAtEachOfItsAddresses(t *testing.T) {
	const nobodys = "192.0.2.1:0"
	var log bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&log, nil))
	listeners, err := listen(t.Context(), []string{"127.0.0.1:0", "[::1]:0", nobodys}, logger)
	if err != nil {
		t.Fatal(err)
	}
	for _, listener := range listeners {
		defer func() { _ = listener.Close() }()
	}
	if len(listeners) != 2 || !strings.Contains(log.String(), nobodys) {
		t.Fatalf("listens at %d addresses and says %q, want the two of this computer and a word about the third", len(listeners), log.String())
	}
	if _, err := listen(t.Context(), []string{nobodys, "127.0.0.1:0"}, logger); err == nil {
		t.Fatal("the hub runs without the address that everybody knows")
	}
}

func TestCheckReadyBelievesOnlyAReadyHub(t *testing.T) {
	for status, ready := range map[int]bool{http.StatusNoContent: true, http.StatusServiceUnavailable: false, http.StatusOK: false} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
				if request.URL.Path != "/readyz" {
					t.Errorf("asked for %s", request.URL.Path)
				}
				response.WriteHeader(status)
			}))
			defer server.Close()
			err := CheckReady(t.Context(), config.Hub{Listen: server.Listener.Addr().String()})
			if (err == nil) != ready {
				t.Fatalf("CheckReady() = %v, want ready = %v", err, ready)
			}
		})
	}
	if err := CheckReady(t.Context(), config.Hub{Listen: "127.0.0.1:1"}); err == nil {
		t.Fatal("a hub that does not run counts as ready")
	}
}
