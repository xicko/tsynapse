package nodelink

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestASlowReaderGetsEveryAnswer(t *testing.T) {
	const requests, pace = 12, writeTimeout - time.Second
	quick := func(context.Context, json.RawMessage, *Stream) (any, error) { return struct{}{}, nil }
	withoutBuffers(t, map[string]Handler{MethodADBRun: quick}, func(t *testing.T, client *client) {
		for number := range requests {
			client.request(number, MethodADBRun, nil)
		}
		for number := range requests {
			time.Sleep(pace)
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
		client.wantEnd(nil)
		if waited := time.Since(started); waited > writeTimeout {
			t.Fatalf("the link ended after %v, want %v", waited, writeTimeout)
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
		if err := <-writing; err != nil {
			t.Fatal(err)
		}
		if open := len(client.peer.calls); open != 1 {
			t.Fatalf("%d calls are open, want 1", open)
		}
	})
}
