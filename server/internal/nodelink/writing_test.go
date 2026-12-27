package nodelink

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
)

func TestASlowReaderGetsEveryAnswer(t *testing.T) {
	const requests, pace = 12, writeTimeout - time.Second
	quick := func(context.Context, json.RawMessage, *Stream) (any, error) { return struct{}{}, nil }
	withoutBuffers(t, map[string]Handler{MethodADBRun: quick}, func(t *testing.T, client *client) {
		for number := range requests {
			client.request(number, MethodADBRun, nil)
		}
		for number := range requests {
			until.StillAfter(pace)
			if answer := client.answer(); answer.Error != nil {
				t.Fatalf("answer %d = %+v", number, answer)
			}
		}
	})
}

func TestAnAnswerThatCannotBeWrittenEndsTheLink(t *testing.T) {
	quick := func(context.Context, json.RawMessage, *Stream) (any, error) { return struct{}{}, nil }
	withoutBuffers(t, map[string]Handler{MethodADBRun: quick}, func(t *testing.T, client *client) {
		client.wire.cut.Store(true)
		client.request(1, MethodADBRun, nil)
		client.wantEnd(nil)
	})
}

func TestAStalledLinkEnds(t *testing.T) {
	withoutBuffers(t, nil, func(t *testing.T, client *client) {
		client.request(1, "no.such", nil)
		started := time.Now()
		client.wantEnd(errStuck)
		if waited := time.Since(started); waited > writeTimeout {
			t.Fatalf("the link ended after %v, want %v", waited, writeTimeout)
		}
	})
}

func TestALinkIsKeptWhileTheOtherSideIsHeard(t *testing.T) {
	const pause = longestWrite - 2*writeTimeout
	withoutBuffers(t, nil, func(t *testing.T, client *client) {
		client.request(1, "no.such", nil)
		for range pause / writeTimeout {
			until.StillAfter(writeTimeout - time.Second)
			client.send(frame{Kind: kindCancel, ID: "n1"})
			until.StillAfter(time.Second)
		}
		if answer := client.answer(); answer.ID != "n1" {
			t.Fatalf("answer = %+v after %v", answer, pause)
		}
	})
}

func TestASideThatSendsAndNeverReadsLosesTheLink(t *testing.T) {
	withoutBuffers(t, nil, func(t *testing.T, client *client) {
		client.request(1, "no.such", nil)
		started := time.Now()
		for client.write(frame{Kind: kindCancel, ID: "n1"}) == nil {
			until.StillAfter(time.Second)
		}
		client.wantEnd(errStuck)
		if waited := time.Since(started); waited < longestWrite || waited > longestWrite+time.Second {
			t.Fatalf("the link ended after %v, want %v", waited, longestWrite)
		}
	})
}

func TestACallerWhoLeavesDoesNotWaitForItsTurn(t *testing.T) {
	withoutBuffers(t, nil, func(t *testing.T, client *client) {
		writing := make(chan error, 1)
		go func() {
			_, err := client.peer.Open(t.Context(), MethodAgentStop, AgentStop{})
			writing <- err
		}()
		synctest.Wait()
		impatient, leave := context.WithTimeout(t.Context(), time.Second)
		defer leave()
		started := time.Now()
		err := client.peer.Call(impatient, MethodAgentSend, AgentSend{}, nil)
		if waited := time.Since(started); !errors.Is(err, context.DeadlineExceeded) || waited != time.Second {
			t.Fatalf("Call() = %v after %v, want a deadline after a second", err, waited)
		}
		if received, err := client.read(); err != nil || received.Method != MethodAgentStop {
			t.Fatalf("received %+v, %v", received, err)
		}
		if err := until.Received(t, writing); err != nil {
			t.Fatal(err)
		}
		if open := len(client.peer.calls); open != 1 {
			t.Fatalf("%d calls are open, want 1", open)
		}
	})
}

func TestALargeFrameOnASlowLineArrives(t *testing.T) {
	const size, bytesPerSecond = 1 << 20, 10 << 10
	received := make(chan int, 1)
	take := func(_ context.Context, body json.RawMessage, _ *Stream) (any, error) {
		received <- len(body)
		return struct{}{}, nil
	}
	withBuffers(t, smallBuffer, nil, func(t *testing.T, client *client) {
		client.join(map[string]Handler{MethodAgentSend: take})
		client.wire.pace.Store(bytesPerSecond)
		started := time.Now()
		if err := client.peer.Call(t.Context(), MethodAgentSend, text(size), nil); err != nil {
			t.Fatalf("Call() = %v after %v", err, time.Since(started))
		}
		if arrived := until.Received(t, received); arrived != size {
			t.Fatalf("received %d bytes", arrived)
		}
		if took := time.Since(started); took < 5*writeTimeout {
			t.Fatalf("the line was not slow, the frame took %v", took)
		}
	})
}

func TestALargeFrameThatStopsMovingEndsTheLink(t *testing.T) {
	withoutBuffers(t, nil, func(t *testing.T, client *client) {
		sent := make(chan error, 1)
		go func() { sent <- client.peer.Call(t.Context(), MethodAgentSend, text(1<<20), nil) }()
		_, message, err := client.connection.Reader(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		half := make([]byte, 100<<10)
		if _, err := io.ReadFull(message, half); err != nil {
			t.Fatal(err)
		}
		started := time.Now()
		if err := until.Received(t, sent); err == nil {
			t.Fatal("the frame arrived")
		}
		if waited := time.Since(started); waited > writeTimeout {
			t.Fatalf("the link ended after %v", waited)
		}
		client.wantEnd(errStuck)
	})
}
