package terminal

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	readSize         = nodelink.TerminalFrameSize / 2
	enoughToSend     = nodelink.TerminalFrameSize - readSize
	pendingReads     = 16
	acknowledgeAfter = nodelink.TerminalWindow / 4
)

type session struct {
	console  *console
	stream   *nodelink.Stream
	usage    *usage
	logger   *slog.Logger
	window   *nodelink.Window
	reads    chan []byte
	typed    chan []byte
	consumed atomic.Int64
	sent     chan struct{}
	exited   chan int
}

func newSession(console *console, stream *nodelink.Stream, usage *usage, logger *slog.Logger) *session {
	return &session{
		console: console,
		stream:  stream,
		usage:   usage,
		logger:  logger,
		window:  nodelink.NewWindow(nodelink.TerminalWindow),
		reads:   make(chan []byte, pendingReads),
		typed:   make(chan []byte, nodelink.TerminalWindow),
		sent:    make(chan struct{}),
		exited:  make(chan int, 1),
	}
}

func (s *session) run(ctx context.Context) (int, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	var group sync.WaitGroup
	defer group.Wait()
	defer s.console.close()
	defer cancel(nil)

	s.send(nodelink.TerminalOutput{})
	go func() { s.exited <- s.console.wait() }()
	group.Go(func() { s.read(ctx) })
	group.Go(func() { s.forward(ctx) })
	group.Go(func() { s.write(ctx) })
	group.Go(func() { cancel(s.receive(ctx)) })

	select {
	case exitCode := <-s.exited:
		s.endProcesses()
		select {
		case <-s.sent:
			return exitCode, nil
		case <-ctx.Done():
			return 0, context.Cause(ctx)
		}
	case <-ctx.Done():
		if s.endProcesses() {
			<-s.exited
		}
		return 0, context.Cause(ctx)
	}
}

func (s *session) endProcesses() bool {
	ended := s.console.end()
	if !ended {
		s.logger.Warn("some processes outlived their terminal")
	}
	return ended
}

func (s *session) read(ctx context.Context) {
	defer close(s.reads)
	for {
		buffer := make([]byte, readSize)
		count, err := s.console.read(buffer)
		if count > 0 {
			s.usage.mark()
			select {
			case s.reads <- buffer[:count]:
			case <-ctx.Done():
			}
		}
		if err != nil {
			return
		}
	}
}

func (s *session) forward(ctx context.Context) {
	defer close(s.sent)
	for output := range s.reads {
		if s.window.Acquire(ctx) == nil {
			s.send(nodelink.TerminalOutput{Data: s.gather(output)})
		}
	}
}

func (s *session) gather(output []byte) []byte {
	for len(output) <= enoughToSend {
		select {
		case more, open := <-s.reads:
			if !open {
				return output
			}
			output = append(output, more...)
		default:
			return output
		}
	}
	return output
}

func (s *session) receive(ctx context.Context) error {
	for {
		var input nodelink.TerminalInput
		if err := s.stream.Receive(ctx, &input); err != nil {
			return err
		}
		if !s.window.Release(input.Acknowledged) {
			return nodelink.Errorf(nodelink.CodeInvalid, "more output was acknowledged than was sent")
		}
		if input.Columns > 0 && input.Rows > 0 {
			s.console.resize(size{columns: input.Columns, rows: input.Rows})
			s.acknowledge()
		}
		if len(input.Data) == 0 {
			continue
		}
		s.usage.mark()
		select {
		case s.typed <- input.Data:
		default:
			return nodelink.Errorf(nodelink.CodeInvalid, "more input was sent than this terminal accepts")
		}
	}
}

func (s *session) write(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case input := <-s.typed:
			s.console.write(input)
			s.acknowledge()
		}
	}
}

func (s *session) acknowledge() {
	if s.consumed.Add(1)%acknowledgeAfter == 0 {
		s.send(nodelink.TerminalOutput{Acknowledged: acknowledgeAfter})
	}
}

func (s *session) send(output nodelink.TerminalOutput) {
	_ = s.stream.Send(context.Background(), output)
}
