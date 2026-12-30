package terminals

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type shell struct {
	request nodelink.TerminalOpen
	stream  *nodelink.Stream
	window  *nodelink.Window
	inputs  chan nodelink.TerminalInput
	closed  <-chan struct{}
	exit    chan int
	manual  bool
	mutex   sync.Mutex
}

func (r *rig) serveShell(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
	started := &shell{
		stream: stream,
		window: nodelink.NewWindow(nodelink.TerminalOutputAhead),
		inputs: make(chan nodelink.TerminalInput, 4096),
		closed: ctx.Done(),
		exit:   make(chan int, 1),
	}
	if err := json.Unmarshal(body, &started.request); err != nil {
		return nil, err
	}
	switch started.request.Directory {
	case "/missing":
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the directory does not exist on this computer")
	case "/slow":
		r.shells <- started
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if err := stream.Send(context.Background(), nodelink.TerminalOutput{}); err != nil {
		return nil, err
	}
	r.shells <- started
	go started.listen(ctx)
	select {
	case code := <-started.exit:
		return nodelink.TerminalExit{ExitCode: code}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (s *shell) listen(ctx context.Context) {
	for {
		var input nodelink.TerminalInput
		if s.stream.Receive(ctx, &input) != nil {
			return
		}
		s.window.Release(input.Acknowledged)
		if len(input.Data) == 0 && input.Columns == 0 {
			continue
		}
		s.inputs <- input
		if !s.acknowledgesByHand() {
			_ = s.stream.Send(context.Background(), nodelink.TerminalOutput{Acknowledged: 1})
		}
	}
}

func (s *shell) acknowledgeByHand() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.manual = true
}

func (s *shell) acknowledgesByHand() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.manual
}

func (s *shell) print(ctx context.Context, output string) error {
	if err := s.window.Acquire(ctx); err != nil {
		return err
	}
	return s.stream.Send(context.Background(), nodelink.TerminalOutput{Data: []byte(output)})
}

func (s *shell) mustPrint(t *testing.T, output string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), patience)
	defer cancel()
	if err := s.print(ctx, output); err != nil {
		t.Fatalf("print %d bytes: %v", len(output), err)
	}
}

func (s *shell) printUntilBlocked(t *testing.T, part func(int) string) string {
	t.Helper()
	var printed strings.Builder
	for index := 0; ; index++ {
		ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
		output := part(index)
		err := s.print(ctx, output)
		cancel()
		if errors.Is(err, context.DeadlineExceeded) {
			return printed.String()
		}
		if err != nil {
			t.Fatal(err)
		}
		printed.WriteString(output)
		if printed.Len() > 64<<20 {
			t.Fatal("the shell was never slowed down")
		}
	}
}

func (s *shell) input(t *testing.T) nodelink.TerminalInput {
	t.Helper()
	select {
	case input := <-s.inputs:
		return input
	case <-time.After(patience):
		t.Fatal("no input arrived")
		return nodelink.TerminalInput{}
	}
}

func (s *shell) wantClosed(t *testing.T) {
	t.Helper()
	select {
	case <-s.closed:
	case <-time.After(patience):
		t.Fatal("the shell was not closed")
	}
}

func (s *shell) wantOpen(t *testing.T) {
	t.Helper()
	select {
	case <-s.closed:
		t.Fatal("the shell was closed")
	default:
	}
}
