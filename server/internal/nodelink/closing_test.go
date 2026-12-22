package nodelink

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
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
