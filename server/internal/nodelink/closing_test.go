package nodelink

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
)

func untilCancelled(ctx context.Context, _ json.RawMessage, _ *Stream) (any, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestStreamsCloseWhileTheLinkEnds(t *testing.T) {
	const links, streams, closers = 20, 128, 4
	for range links {
		hub, node := connect(t, nil, map[string]Handler{MethodTerminalOpen: untilCancelled})
		opened := make(chan *Stream, streams)
		for range streams {
			stream, err := hub.Open(t.Context(), MethodTerminalOpen, TerminalOpen{})
			if err != nil {
				t.Fatal(err)
			}
			opened <- stream
		}
		close(opened)
		var group sync.WaitGroup
		for range closers {
			group.Go(func() {
				for stream := range opened {
					if len(opened) == streams/2 {
						_ = node.connection.CloseNow()
					}
					stream.Close()
					if err := stream.Result(t.Context(), nil); !errors.Is(err, ErrStreamEnded) && !errors.Is(err, ErrDisconnected) {
						t.Errorf("Result() = %v on a closed stream", err)
					}
				}
			})
		}
		group.Wait()
	}
}

func TestAClosedStreamIsWaitedFor(t *testing.T) {
	withoutBuffers(t, nil, func(t *testing.T, client *client) {
		node := NewPeer(client.connection, "n", nil, slog.New(slog.DiscardHandler))
		stream, err := node.Open(t.Context(), MethodAgentSync, AgentSync{})
		if err != nil {
			t.Fatal(err)
		}
		node.turn <- struct{}{}
		go stream.Close()
		ended := make(chan struct{})
		go func() {
			defer close(ended)
			<-time.After(time.Second)
			node.shutdown()
			node.group.Wait()
		}()
		until.StillAfter(2 * time.Second)
		select {
		case <-ended:
			t.Fatal("the link did not wait for the cancellation that it still sends")
		default:
		}
		until.Received(t, node.turn)
		until.Received(t, ended)
	})
}
