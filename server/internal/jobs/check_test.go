package jobs

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var testServerAddress = netip.MustParseAddr("127.0.0.1")

func refusedExceptTestServer(address netip.Addr) bool {
	return address != testServerAddress && isRefusedAddress(address)
}

func serve(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func countVisits(t *testing.T, network, address string) (string, *atomic.Int32) {
	t.Helper()
	listener, err := new(net.ListenConfig).Listen(t.Context(), network, address)
	if err != nil {
		t.Skipf("this computer cannot listen on %s: %v", address, err)
	}
	visits := &atomic.Int32{}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			visits.Add(1)
		}
	}
	server.Listener = listener
	server.Start()
	t.Cleanup(server.Close)
	return listener.Addr().String(), visits
}

func TestCheckReadsTheAnswer(t *testing.T) {
	t.Parallel()
	server := serve(t, func(response http.ResponseWriter, request *http.Request) {
		var status int
		if _, err := fmt.Sscanf(request.URL.Path, "/%d", &status); err != nil || request.Method != http.MethodGet {
			status = http.StatusTeapot
		}
		response.WriteHeader(status)
	})
	checker := newChecker(refusedExceptTestServer, checkTimeout)
	cases := map[int]health{
		200: {true, "answered 200 OK"},
		204: {true, "answered 204 No Content"},
		299: {true, "answered 299"},
		301: {false, "answered 301 Moved Permanently"},
		404: {false, "answered 404 Not Found"},
		503: {false, "answered 503 Service Unavailable"},
	}
	for status, want := range cases {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			if got := checker.check(t.Context(), fmt.Sprintf("%s/%d", server.URL, status)); got != want {
				t.Fatalf("check() = %+v, want %+v", got, want)
			}
		})
	}
}

func TestCheckFollowsAtMostThreeRedirects(t *testing.T) {
	t.Parallel()
	server := serve(t, func(response http.ResponseWriter, request *http.Request) {
		var left int
		if _, err := fmt.Sscanf(request.URL.Path, "/%d", &left); err == nil && left > 0 {
			http.Redirect(response, request, fmt.Sprintf("/%d", left-1), http.StatusFound)
		}
	})
	checker := newChecker(refusedExceptTestServer, checkTimeout)
	if got := checker.check(t.Context(), server.URL+"/3"); !got.healthy {
		t.Fatalf("three redirects: %+v", got)
	}
	if got := checker.check(t.Context(), server.URL+"/4"); got.healthy || got.message != "more than 3 redirects" {
		t.Fatalf("four redirects: %+v", got)
	}
}

func TestCheckRefusesARedirect(t *testing.T) {
	t.Parallel()
	hidden, visits := countVisits(t, "tcp6", "[::1]:0")
	cases := map[string]struct {
		target string
		want   string
	}{
		"to loopback":                  {"http://" + hidden + "/", "the address ::1 is not allowed"},
		"to cloud metadata":            {"http://169.254.169.254/latest/meta-data/", "the address 169.254.169.254 is not allowed"},
		"to cloud metadata over https": {"https://169.254.169.254/", "the address 169.254.169.254 is not allowed"},
		"to mapped loopback":           {"http://[::ffff:127.0.0.2]/", "the address 127.0.0.2 is not allowed"},
		"to a zone with a message":     {"http://[fe80::1%25sign%20in%20here]/", "the address fe80::1 is not allowed"},
		"to a file":                    {"file:///etc/hosts", errRedirectScheme.Error()},
		"to ftp":                       {"ftp://files.example/", errRedirectScheme.Error()},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			server := serve(t, func(response http.ResponseWriter, request *http.Request) {
				http.Redirect(response, request, testCase.target, http.StatusFound)
			})
			got := newChecker(refusedExceptTestServer, checkTimeout).check(t.Context(), server.URL)
			if got.healthy || got.message != testCase.want {
				t.Fatalf("check() = %+v, want %q", got, testCase.want)
			}
		})
	}
	if visits.Load() != 0 {
		t.Fatal("the refused address was reached")
	}
}

func TestCheckGivesUp(t *testing.T) {
	t.Parallel()
	if checkTimeout != 10*time.Second {
		t.Fatalf("the timeout is %s", checkTimeout)
	}
	release := make(chan struct{})
	server := serve(t, func(http.ResponseWriter, *http.Request) { <-release })
	defer close(release)
	got := newChecker(refusedExceptTestServer, 50*time.Millisecond).check(t.Context(), server.URL)
	if got.healthy || got.message != "no answer within 50ms" {
		t.Fatalf("check() = %+v", got)
	}
}

func TestCheckLeavesTheBody(t *testing.T) {
	t.Parallel()
	ended := make(chan error, 1)
	server := serve(t, func(response http.ResponseWriter, _ *http.Request) {
		chunk := strings.Repeat("x", 32<<10)
		for {
			if _, err := io.WriteString(response, chunk); err != nil {
				ended <- err
				return
			}
		}
	})
	if got := newChecker(refusedExceptTestServer, checkTimeout).check(t.Context(), server.URL); !got.healthy {
		t.Fatalf("check() = %+v", got)
	}
	if err := <-ended; err == nil {
		t.Fatal("the whole body was read")
	}
}

func TestCheckNeverUsesAProxy(t *testing.T) {
	t.Parallel()
	transport, found := newChecker(isRefusedAddress, checkTimeout).client.Transport.(*http.Transport)
	if !found || transport.Proxy != nil {
		t.Fatal("a proxy would hide the address that is dialled")
	}
}

func TestCheckKeepsTheAddressToItself(t *testing.T) {
	t.Parallel()
	headers := make(chan http.Header, 2)
	last := serve(t, func(_ http.ResponseWriter, request *http.Request) { headers <- request.Header })
	next := serve(t, func(response http.ResponseWriter, request *http.Request) {
		headers <- request.Header
		http.Redirect(response, request, last.URL+"/welcome", http.StatusFound)
	})
	first := serve(t, func(response http.ResponseWriter, request *http.Request) {
		http.Redirect(response, request, next.URL+"/login?key=hidden", http.StatusFound)
	})
	if got := newChecker(refusedExceptTestServer, checkTimeout).check(t.Context(), first.URL+"/health?token=hidden"); !got.healthy {
		t.Fatalf("check() = %+v", got)
	}
	for range cap(headers) {
		if sent := fmt.Sprint(<-headers); strings.Contains(sent, "hidden") || strings.Contains(sent, "Referer") {
			t.Fatalf("the redirect target was told %s", sent)
		}
	}
}

func TestRefusedAddresses(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"127.0.0.1":              true,
		"127.255.255.254":        true,
		"::1":                    true,
		"0.0.0.0":                true,
		"::":                     true,
		"169.254.0.1":            true,
		"169.254.169.254":        true,
		"fe80::1":                true,
		"fe80::1%en0":            true,
		"100.100.100.200":        true,
		"168.63.129.16":          true,
		"192.0.0.192":            true,
		"fd00:ec2::254":          true,
		"fd20:ce::254":           true,
		"224.0.0.1":              true,
		"255.255.255.255":        true,
		"ff02::1":                true,
		"::ffff:127.0.0.1":       true,
		"::ffff:169.254.169.254": true,
		"::7f00:1":               true,
		"64:ff9b::a9fe:a9fe":     true,
		"64:ff9b::7f00:1":        true,
		"64:ff9b::808:808":       false,
		"8.8.8.8":                false,
		"10.0.0.5":               false,
		"192.168.0.20":           false,
		"100.64.0.9":             false,
		"::ffff:8.8.8.8":         false,
		"2606:4700:4700::1111":   false,
		"fd7a:115c:a1e0::9":      false,

		"100.100.100.100":                  true,
		"100.100.100.101":                  false,
		"fd7a:115c:a1e0::53":               true,
		"::ffff:0:169.254.169.254":         true,
		"::ffff:0:10.0.0.5":                false,
		"64:ff9b:1::a9fe:a9fe":             true,
		"64:ff9b:1:a9fe:a9:fe00::":         true,
		"64:ff9b:1:7f00:0:100:808:808":     true,
		"2002:a9fe:a9fe::":                 true,
		"2002:7f00:1::1":                   true,
		"2002:808:808::7f00:1":             false,
		"fd7a:115c:a1e0:b1a:0:7:a9fe:a9fe": true,
		"fd7a:115c:a1e0:b1a:0:7:7f00:1":    true,
		"fd7a:115c:a1e0:b1a:0:7:6464:6464": true,
		"fd7a:115c:a1e0:b1a:0:7:a00:5":     false,
	}
	for text, want := range cases {
		if got := isRefusedAddress(netip.MustParseAddr(text)); got != want {
			t.Errorf("isRefusedAddress(%s) = %v, want %v", text, got, want)
		}
	}
}
