package nodelink

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"
)

func TestDataNobodyReadsEndsTheRequest(t *testing.T) {
	for name, test := range map[string]struct{ size, frames int }{
		"many bytes":  {16 << 10, limitsOf(MethodAgentApproval).backlog/(16<<10) + 1},
		"many frames": {4, streamFrames + 1},
	} {
		t.Run(name, func(t *testing.T) {
			client := connectClient(t, map[string]Handler{MethodAgentApproval: untilCancelled})
			client.request(1, MethodAgentApproval, nil)
			data := frame{Kind: kindData, ID: "n1", Body: text(test.size)}
			for range test.frames - 1 {
				client.send(data)
			}
			client.request(2, "no.such", nil)
			if answer := client.answer(); answer.ID != "n2" {
				t.Fatalf("answer = %+v before too much data was sent", answer)
			}
			client.send(data)
			if answer := client.answer(); answer.ID != "n1" || answer.Error == nil {
				t.Fatalf("answer = %+v, want an error", answer)
			}
		})
	}
}

func TestACallerWhoDoesNotReadLosesOnlyItsStream(t *testing.T) {
	cancelled := make(chan struct{})
	hub, _ := connect(t, nil, map[string]Handler{
		MethodTerminalOpen: func(ctx context.Context, _ json.RawMessage, stream *Stream) (any, error) {
			defer close(cancelled)
			for ctx.Err() == nil {
				_ = stream.Send(ctx, text(64<<10))
			}
			return nil, ctx.Err()
		},
		MethodAgentStop: func(context.Context, json.RawMessage, *Stream) (any, error) { return struct{}{}, nil },
	})
	stream, err := hub.Open(t.Context(), MethodTerminalOpen, TerminalOpen{})
	if err != nil {
		t.Fatal(err)
	}
	until.Received(t, cancelled)
	frames := 0
	for err == nil {
		if err = stream.Receive(t.Context(), nil); err == nil {
			frames++
		}
	}
	if want := limitsOf(MethodTerminalOpen).backlog / (64 << 10); !errors.Is(err, ErrOverflow) || frames != want {
		t.Fatalf("received %d frames and then %v, want %d and an overflow", frames, err, want)
	}
	if err := hub.Call(t.Context(), MethodAgentStop, AgentStop{}, nil); err != nil {
		t.Fatalf("Call() = %v after a stream was lost", err)
	}
}

func TestAReaderWhoKeepsUpHasNoLimit(t *testing.T) {
	hub, _ := connect(t, nil, map[string]Handler{MethodADBRun: echoTerminal})
	stream, err := hub.Open(t.Context(), MethodADBRun, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	const size = 24 << 10
	for range 4 * limitsOf(MethodADBRun).backlog / size {
		var shown TerminalOutput
		if err := stream.Send(t.Context(), TerminalInput{Data: make([]byte, size)}); err != nil {
			t.Fatal(err)
		}
		if err := stream.Receive(t.Context(), &shown); err != nil || len(shown.Data) != size {
			t.Fatalf("received %d bytes, %v", len(shown.Data), err)
		}
	}
}

func TestAStreamHasNoGapAfterAnOverflow(t *testing.T) {
	received := make(chan []int, 1)
	client := connectClient(t, map[string]Handler{
		MethodAgentSync: func(ctx context.Context, _ json.RawMessage, stream *Stream) (any, error) {
			<-ctx.Done()
			var numbers []int
			for {
				var number int
				if err := stream.Receive(context.Background(), &number); err != nil {
					received <- numbers
					return nil, err
				}
				numbers = append(numbers, number)
			}
		},
	})
	client.request(1, MethodAgentSync, nil)
	for number := range 8 * streamFrames {
		client.send(frame{Kind: kindData, ID: "n1", Body: json.RawMessage(strconv.Itoa(number))})
	}
	numbers := until.Received(t, received)
	if len(numbers) != streamFrames {
		t.Errorf("received %d frames, want the first %d", len(numbers), streamFrames)
	}
	for index, number := range numbers {
		if index != number {
			t.Fatalf("frame %d arrived in the place of %d", number, index)
		}
	}
}

func TestAStreamEndsWithItsHandler(t *testing.T) {
	kept, finish := make(chan *Stream, 1), make(chan struct{})
	client := connectClient(t, map[string]Handler{
		MethodAgentSync: func(_ context.Context, _ json.RawMessage, stream *Stream) (any, error) {
			kept <- stream
			<-finish
			return struct{}{}, nil
		},
	})
	client.request(1, MethodAgentSync, nil)
	stream := until.Received(t, kept)
	for range 5 {
		client.send(frame{Kind: kindData, ID: "n1", Body: text(8)})
	}
	until.True(t, "the data arrives", func() bool { return len(stream.inbound) == 5 })
	close(finish)
	if answer := client.answer(); answer.ID != "n1" || answer.Error != nil {
		t.Fatalf("answer = %+v", answer)
	}
	if err := stream.Send(t.Context(), "late"); !errors.Is(err, ErrStreamEnded) {
		t.Fatalf("Send() = %v after the handler ended, want ErrStreamEnded", err)
	}
	if left := len(stream.inbound); left != 0 {
		t.Fatalf("%d frames are kept for a handler that ended", left)
	}
}

func TestDataSentUnderARepeatedKeyIsCountedInFull(t *testing.T) {
	client := connectClient(t, map[string]Handler{MethodAgentApproval: untilCancelled})
	client.request(1, MethodAgentApproval, nil)
	client.sendRepeated(`{"kind":"data","id":"n1"`, text(limitsOf(MethodAgentApproval).backlog+1))
	if answer := client.answer(); answer.ID != "n1" || answer.Error == nil {
		t.Fatalf("answer = %+v, want an error", answer)
	}
}
