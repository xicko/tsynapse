package nodelink

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

const smallBuffer = 2

func TestOnlyAQuietLinkIsPinged(t *testing.T) {
	withBuffers(t, smallBuffer, nil, func(t *testing.T, client *client) {
		go func() {
			for {
				if _, err := client.read(); err != nil {
					return
				}
			}
		}()
		time.Sleep(pingInterval / 4)
		for range 10 {
			time.Sleep(pingInterval / 2)
			client.send(frame{Kind: kindCancel, ID: "n1"})
		}
		if pings := client.pings.Load(); pings != 0 {
			t.Fatalf("a link that is in use was pinged %d times", pings)
		}
		time.Sleep(3 * pingInterval)
		if pings := client.pings.Load(); pings != 2 {
			t.Fatalf("a quiet link was pinged %d times in three intervals, want 2", pings)
		}
	})
}

func TestAQuietLinkStaysOpen(t *testing.T) {
	quick := func(context.Context, json.RawMessage, *Stream) (any, error) { return struct{}{}, nil }
	withBuffers(t, smallBuffer, nil, func(t *testing.T, client *client) {
		client.join(map[string]Handler{MethodWakeSend: quick})
		for range 3 {
			time.Sleep(time.Hour)
			if err := client.peer.Call(t.Context(), MethodWakeSend, WakeSend{}, nil); err != nil {
				t.Fatalf("Call() = %v after an hour of silence", err)
			}
		}
	})
}

func TestASilentLinkEnds(t *testing.T) {
	withBuffers(t, smallBuffer, nil, func(t *testing.T, client *client) {
		time.Sleep(pingInterval / 2)
		client.send(frame{Kind: kindCancel, ID: "n1"})
		started := time.Now()
		client.wantEnd(nil)
		if waited := time.Since(started); waited < pingInterval || waited > 2*pingInterval+writeTimeout {
			t.Fatalf("the link ended after %v of silence", waited)
		}
	})
}
