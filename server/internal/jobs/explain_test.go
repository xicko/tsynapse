package jobs

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/wording"
)

func serveConnections(t *testing.T, handle func(connection *net.TCPConn)) string {
	t.Helper()
	listener, err := net.ListenTCP("tcp4", net.TCPAddrFromAddrPort(netip.AddrPortFrom(testServerAddress, 0)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		for {
			connection, err := listener.AcceptTCP()
			if err != nil {
				return
			}
			_, _ = http.ReadRequest(bufio.NewReader(connection))
			handle(connection)
			_ = connection.Close()
		}
	}()
	return "http://" + listener.Addr().String() + "/"
}

func serveText(t *testing.T, text string) string {
	t.Helper()
	return serveConnections(t, func(connection *net.TCPConn) { _, _ = io.WriteString(connection, text) })
}

func TestCheckNeverRepeatsWhatTheOtherSideSent(t *testing.T) {
	t.Parallel()
	flood := strings.Repeat("B", 60_000)
	cases := map[string]string{
		"nothing":                  "",
		"another protocol":         "db_password=hunter2 api_key=abcdef\n",
		"a header without a colon": "HTTP/1.1 200 OK\r\nsession token abc123\r\n\r\n",
		"a long line":              flood + "\n",
		"a header that never ends": "HTTP/1.1 200 OK\r\nX-Flood: " + strings.Repeat(flood, 4),
		"a redirect to nonsense":   "HTTP/1.1 302 Found\r\nLocation: http://%zz sign in at evil.example " + flood + "\r\n\r\n",
		"a length that is no size": "HTTP/1.1 200 OK\r\nContent-Length: sign in\r\n\r\n",
		"an unknown encoding":      "HTTP/1.1 200 OK\r\nTransfer-Encoding: sign in\r\n\r\n",
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			got := newChecker(refusedExceptTestServer, checkTimeout).check(t.Context(), serveText(t, text))
			if want := (health{message: wording.Say("there was no valid HTTP answer")}); got != want {
				t.Fatalf("check() = %.200v, want %v", got, want)
			}
		})
	}
	t.Run("its own words for a status", func(t *testing.T) {
		address := serveText(t, "HTTP/1.1 503 sign in at evil.example\r\nContent-Length: 0\r\n\r\n")
		got := newChecker(refusedExceptTestServer, checkTimeout).check(t.Context(), address)
		if want := (health{message: wording.Say("answered %d %s", 503, "Service Unavailable")}); got != want {
			t.Fatalf("check() = %v, want %v", got, want)
		}
	})
}

func TestCheckExplainsAConnectionThatIsRefused(t *testing.T) {
	t.Parallel()
	server := serve(t, func(http.ResponseWriter, *http.Request) {})
	server.Close()
	got := newChecker(refusedExceptTestServer, checkTimeout).check(t.Context(), server.URL+"/?token=hidden")
	if want := (health{message: wording.Say("the connection was refused")}); got != want {
		t.Fatalf("check() = %v, want %v", got, want)
	}
}

func TestCheckExplainsAConnectionThatBreaks(t *testing.T) {
	t.Parallel()
	address := serveConnections(t, func(connection *net.TCPConn) { _ = connection.SetLinger(0) })
	got := newChecker(refusedExceptTestServer, checkTimeout).check(t.Context(), address)
	if want := (health{message: wording.Say("the connection failed")}); got != want {
		t.Fatalf("check() = %v, want %v", got, want)
	}
}

func TestCheckExplainsACertificate(t *testing.T) {
	t.Parallel()
	server := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	t.Cleanup(server.Close)
	trusted := x509.NewCertPool()
	trusted.AddCert(server.Certificate())
	expired := server.Certificate().NotAfter.Add(time.Hour)
	cases := map[string]struct {
		settings *tls.Config
		want     health
	}{
		"trusted":           {&tls.Config{RootCAs: trusted, MinVersion: tls.VersionTLS12}, health{true, wording.Say("answered %d %s", 200, "OK")}},
		"not trusted":       {&tls.Config{RootCAs: x509.NewCertPool(), MinVersion: tls.VersionTLS12}, health{false, wording.Say("the certificate is not trusted")}},
		"of another host":   {&tls.Config{RootCAs: trusted, MinVersion: tls.VersionTLS12, ServerName: "shop.example"}, health{false, wording.Say("the certificate is for another host")}},
		"past its last day": {&tls.Config{RootCAs: trusted, MinVersion: tls.VersionTLS12, Time: func() time.Time { return expired }}, health{false, wording.Say("the certificate has expired or is not valid yet")}},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			checker := newChecker(refusedExceptTestServer, checkTimeout)
			transport, found := checker.client.Transport.(*http.Transport)
			if !found {
				t.Fatal("the checker has another transport")
			}
			transport.TLSClientConfig = testCase.settings
			if got := checker.check(t.Context(), server.URL); got != testCase.want {
				t.Fatalf("check() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestCheckExplainsAPlainAnswerToAnEncryptedRequest(t *testing.T) {
	t.Parallel()
	server := serve(t, func(http.ResponseWriter, *http.Request) {})
	address := strings.Replace(server.URL, "http://", "https://", 1)
	got := newChecker(refusedExceptTestServer, checkTimeout).check(t.Context(), address)
	if want := (health{message: wording.Say("there was no valid HTTP answer")}); got != want {
		t.Fatalf("check() = %v, want %v", got, want)
	}
}
