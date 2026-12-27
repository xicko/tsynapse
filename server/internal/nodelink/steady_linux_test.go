package nodelink

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestALineThatMovesSlowlyKeepsTheLink(t *testing.T) {
	const part, taken = 32 << 10, 256 << 10
	peers := make(chan *Peer, 1)
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		connection, err := Accept(response, request)
		if err != nil {
			t.Error(err)
			return
		}
		peer := NewPeer(connection, "h", nil, slog.New(slog.DiscardHandler))
		peers <- peer
		_ = peer.Run(request.Context())
	}))
	defer server.Close()
	reader, _, err := websocket.Dial(t.Context(), strings.Replace(server.URL, "http", "ws", 1), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reader.CloseNow() }()
	reader.SetReadLimit(readLimit)

	stream, err := (<-peers).Open(t.Context(), MethodAgentInstallSimulated, struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	written, ended := make(chan struct{}, streamFrames), make(chan error, 1)
	go func() {
		for body := text(part); ; written <- struct{}{} {
			if err := stream.Send(context.Background(), body); err != nil {
				ended <- err
				return
			}
		}
	}()
	waiting := waitUntilFull(written)
	for read := 0; read < taken; {
		_, message, err := reader.Read(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		read += len(message)
	}
	select {
	case <-written:
	case err := <-ended:
		t.Fatalf("%d KB waited for the reader, it took %d KB, and the link ended: %v", waiting*part>>10, taken>>10, err)
	}
}

func waitUntilFull(written <-chan struct{}) (frames int) {
	<-written
	for frames = 1; ; frames++ {
		select {
		case <-written:
		case <-time.After(200 * time.Millisecond):
			return frames
		}
	}
}
