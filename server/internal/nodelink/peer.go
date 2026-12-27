package nodelink

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

const (
	readLimit    = 4 << 20
	writeTimeout = 10 * time.Second
	longestWrite = time.Minute
	pieceBytes   = 32 << 10
)

var (
	ErrStreamEnded = errors.New("the stream ended")

	errLongName = errors.New("a link frame has an id or a method that is too long")
	errSilent   = errors.New("the other side was silent and did not answer a test")
	errStuck    = errors.New("the other side took nothing for too long")
)

type Handler func(ctx context.Context, body json.RawMessage, stream *Stream) (any, error)

type Peer struct {
	connection *websocket.Conn
	handlers   map[string]Handler
	logger     *slog.Logger
	side       string
	sequence   atomic.Uint64

	rooms    map[string]*room
	refusals *refusals
	turn     chan struct{}

	clock     func() time.Time
	created   time.Time
	lastHeard atomic.Int64

	mutex   sync.Mutex
	closed  bool
	broken  error
	calls   map[string]*Stream
	serving map[string]*serving
	group   sync.WaitGroup
}

func NewPeer(connection *websocket.Conn, side string, handlers map[string]Handler, logger *slog.Logger) *Peer {
	connection.SetReadLimit(readLimit)
	rooms := make(map[string]*room, len(handlers))
	for method := range handlers {
		rooms[method] = &room{limits: limitsOf(method)}
	}
	return &Peer{
		connection: connection,
		handlers:   handlers,
		logger:     logger,
		side:       side,
		clock:      time.Now,
		created:    time.Now(),
		rooms:      rooms,
		refusals:   newRefusals(),
		turn:       make(chan struct{}, 1),
		calls:      map[string]*Stream{},
		serving:    map[string]*serving{},
	}
}

func (p *Peer) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer p.group.Wait()
	defer p.shutdown()
	defer cancel()

	p.group.Go(func() { p.keepAlive(ctx) })
	p.group.Go(func() { p.sendRefusals(ctx) })
	for {
		message, err := p.listen(ctx)
		if err != nil {
			return p.whyBroken(fmt.Errorf("read from the link: %w", err))
		}
		var received frame
		if err := json.Unmarshal(message, &received); err != nil {
			return fmt.Errorf("decode a link frame: %w", err)
		}
		if err := p.dispatch(ctx, received); err != nil {
			return err
		}
	}
}

func (p *Peer) Call(ctx context.Context, method string, parameters, result any) error {
	stream, err := p.Open(ctx, method, parameters)
	if err != nil {
		return err
	}
	defer stream.Close()
	return stream.Result(ctx, result)
}

func (p *Peer) Open(ctx context.Context, method string, parameters any) (*Stream, error) {
	body, err := json.Marshal(parameters)
	if err != nil {
		return nil, fmt.Errorf("encode %s: %w", method, err)
	}
	stream := newStream(p, p.side+strconv.FormatUint(p.sequence.Add(1), 10), limitsOf(method).backlog)
	stream.method = method
	p.mutex.Lock()
	if p.closed {
		p.mutex.Unlock()
		return nil, ErrDisconnected
	}
	p.calls[stream.id] = stream
	p.mutex.Unlock()

	if err := p.write(ctx, frame{Kind: kindRequest, ID: stream.id, Method: method, Body: body}); err != nil {
		p.forget(stream.id)
		return nil, err
	}
	return stream, nil
}

func (p *Peer) dispatch(ctx context.Context, received frame) error {
	if len(received.ID) > nameLimit || len(received.Method) > nameLimit {
		return errLongName
	}
	switch received.Kind {
	case kindRequest:
		return p.serve(ctx, received)
	case kindResponse:
		if stream := p.forget(received.ID); stream != nil {
			stream.finish(received.Body, errorOrNil(received.Error))
		}
	case kindData:
		p.deliver(received)
	case kindCancel:
		if active := p.served(received.ID); active != nil {
			active.cancel()
		}
	}
	return nil
}

func (p *Peer) deliver(received frame) {
	p.mutex.Lock()
	stream := p.calls[received.ID]
	active := p.serving[received.ID]
	p.mutex.Unlock()
	switch {
	case stream != nil && !stream.push(received.Body):
		stream.finish(nil, ErrOverflow)
		p.cancel(stream)
	case active != nil && !active.stream.push(received.Body):
		active.stream.finish(nil, ErrOverflow)
		active.cancel()
	}
}

func (p *Peer) cancel(stream *Stream) {
	if p.withdraw(stream.id) {
		stream.finish(nil, ErrStreamEnded)
	}
}

func (p *Peer) endCalls(capability Capability, reason error) {
	p.mutex.Lock()
	var ended []*Stream
	for _, stream := range p.calls {
		if capabilityOf(stream.method) == capability {
			ended = append(ended, stream)
		}
	}
	p.mutex.Unlock()
	for _, stream := range ended {
		if p.withdraw(stream.id) {
			stream.finish(nil, reason)
		}
	}
}

func (p *Peer) withdraw(id string) bool {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.calls[id] == nil {
		return false
	}
	delete(p.calls, id)
	p.group.Go(func() { p.tell(frame{Kind: kindCancel, ID: id}) })
	return true
}

func (p *Peer) forget(id string) *Stream {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	stream := p.calls[id]
	delete(p.calls, id)
	return stream
}

func (p *Peer) shutdown() {
	p.mutex.Lock()
	p.closed = true
	calls := p.calls
	p.calls = map[string]*Stream{}
	for _, active := range p.serving {
		active.cancel()
		active.stream.finish(nil, ErrDisconnected)
	}
	p.mutex.Unlock()
	for _, stream := range calls {
		stream.finish(nil, ErrDisconnected)
	}
	_ = p.connection.CloseNow()
}

func (p *Peer) breakOff(reason error) {
	_ = p.whyBroken(reason)
	_ = p.connection.CloseNow()
}

func (p *Peer) whyBroken(reason error) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.broken == nil {
		p.broken = reason
	}
	return p.broken
}

func (p *Peer) tell(message frame) bool {
	err := p.write(context.Background(), message)
	if err != nil {
		p.logger.Debug("write a link frame", "kind", message.Kind, "error", err)
	}
	return err == nil
}

func (p *Peer) write(ctx context.Context, message frame) error {
	encoded, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("encode a link frame: %w", err)
	}
	if err := p.takeTurn(ctx); err != nil {
		return err
	}
	return p.writeInTurn(ctx, encoded)
}

func (p *Peer) writeInTurn(ctx context.Context, encoded []byte) error {
	defer func() { <-p.turn }()
	ctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	defer cancel()
	var began atomic.Int64
	began.Store(int64(p.age()))
	stuck := time.AfterFunc(writeTimeout, func() {
		if !p.movesOn(ctx, &began) {
			_ = p.whyBroken(errStuck)
			cancel()
		}
	})
	defer stuck.Stop()
	moved := func() {
		began.Store(int64(p.age()))
		stuck.Reset(writeTimeout)
	}
	if err := p.writePieces(ctx, encoded, moved); err != nil {
		err = fmt.Errorf("write to the link: %w", err)
		p.breakOff(err)
		return fmt.Errorf("%w: %w", ErrDisconnected, err)
	}
	return nil
}

func (p *Peer) movesOn(ctx context.Context, began *atomic.Int64) bool {
	piece := began.Load()
	seen := piece
	for waited := writeTimeout; waited < longestWrite && p.lastHeard.Load() > seen; waited += writeTimeout {
		seen = int64(p.age())
		select {
		case <-ctx.Done():
			return true
		case <-time.After(writeTimeout):
		}
		if began.Load() != piece {
			return true
		}
	}
	return false
}

func (p *Peer) writePieces(ctx context.Context, encoded []byte, moved func()) error {
	if len(encoded) <= pieceBytes {
		return p.connection.Write(ctx, websocket.MessageText, encoded)
	}
	message, err := p.connection.Writer(ctx, websocket.MessageText)
	if err != nil {
		return err
	}
	for piece := range slices.Chunk(encoded, pieceBytes) {
		if _, err := message.Write(piece); err != nil {
			return err
		}
		moved()
	}
	return message.Close()
}

func (p *Peer) takeTurn(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case p.turn <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func errorOrNil(linkError *Error) error {
	if linkError == nil {
		return nil
	}
	return linkError
}
