package files

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"net/netip"
	"testing"
	"time"
)

func TestAStrangerCannotHoldAConnection(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.patience.body = 50 * time.Millisecond
	sent := h.introduce(described("a.txt", pattern(10, 1)))
	host := netip.AddrPortFrom(here, sent.Port).String()
	for request, want := range map[string]int{
		"OPTIONS /api/v1/uploads/x": http.StatusNoContent,
		"POST /nothing":             http.StatusNotFound,
		"POST /api/v1/uploads/x":    http.StatusMethodNotAllowed,
	} {
		connection, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", host)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(connection, request+" HTTP/1.1\r\nHost: "+host+"\r\nContent-Length: 1\r\n\r\n"); err != nil {
			t.Fatal(err)
		}
		if err := connection.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
		reader := bufio.NewReader(connection)
		response, err := http.ReadResponse(reader, nil)
		if err != nil || response.StatusCode != want {
			t.Fatalf("%s got %v, %v, want %d", request, response, err, want)
		}
		_ = response.Body.Close()
		if _, err := io.Copy(io.Discard, reader); err != nil {
			t.Fatalf("%s keeps its connection: %v", request, err)
		}
		_ = connection.Close()
	}
}
