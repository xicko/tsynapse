package nodelink

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

const (
	readLimit    = 4 << 20
	writeTimeout = 10 * time.Second
	pingInterval = 20 * time.Second
)

var ErrStreamEnded = errors.New("the stream ended")

type Handler func(ctx context.Context, body json.RawMessage, stream *Stream) (any, error)

type Peer struct {
	connection *websocket.Conn
	handlers   map[string]Handler
	logger     *slog.Logger
	side       string
	sequence   atomic.Uint64
	turn       chan struct{}

	mutex   sync.Mutex
	closed  bool
	calls   map[string]*Stream
	serving map[string]*serving
	group   sync.WaitGroup
}

type serving struct {
	stream *Stream
	cancel context.CancelFunc
}

func NewPeer(connection *websocket.Conn, side string, handlers map[string]Handler, logger *slog.Logger) *Peer {
	connection.SetReadLimit(readLimit)
	return &Peer{
		connection: connection,
		handlers:   handlers,
		logger:     logger,
		side:       side,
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

	p.group.Go(func() { p.keepAlive(ctx, cancel) })
	for {
		_, message, err := p.connection.Read(ctx)
		if err != nil {
			return fmt.Errorf("read from the link: %w", err)
		}
		var received frame
		if err := json.Unmarshal(message, &received); err != nil {
			return fmt.Errorf("decode a link frame: %w", err)
		}
		p.dispatch(ctx, received)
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
	stream := newStream(p, p.side+strconv.FormatUint(p.sequence.Add(1), 10))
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

func (p *Peer) dispatch(ctx context.Context, received frame) {
	switch received.Kind {
	case kindRequest:
		p.serve(ctx, received)
	case kindResponse:
		if stream := p.forget(received.ID); stream != nil {
			stream.finish(received.Body, errorOrNil(received.Error))
		}
	case kindData:
		p.deliver(received)
	case kindCancel:
		p.mutex.Lock()
		active := p.serving[received.ID]
		p.mutex.Unlock()
		if active != nil {
			active.cancel()
		}
	}
}

func (p *Peer) serve(ctx context.Context, received frame) {
	ctx, cancel := context.WithCancel(ctx)
	stream := newStream(p, received.ID)
	p.mutex.Lock()
	p.serving[received.ID] = &serving{stream: stream, cancel: cancel}
	p.mutex.Unlock()

	p.group.Go(func() {
		defer cancel()
		result, err := p.handle(ctx, received, stream)
		p.mutex.Lock()
		delete(p.serving, received.ID)
		p.mutex.Unlock()
		stream.finish(nil, nil)

		response := frame{Kind: kindResponse, ID: received.ID}
		if err == nil {
			response.Body, err = json.Marshal(result)
		}
		if err != nil {
			response.Error = p.publicError(received.Method, err)
		}
		if err := p.write(context.WithoutCancel(ctx), response); err != nil {
			p.logger.Debug("answer a link request", "method", received.Method, "error", err)
		}
	})
}

func (p *Peer) handle(ctx context.Context, received frame, stream *Stream) (any, error) {
	handler, found := p.handlers[received.Method]
	if !found {
		return nil, Errorf(CodeUnknownMethod, "%s is not supported here", received.Method)
	}
	return handler(ctx, received.Body, stream)
}

func (p *Peer) publicError(method string, err error) *Error {
	var linkError *Error
	if errors.As(err, &linkError) {
		return linkError
	}
	if errors.Is(err, context.Canceled) {
		return Errorf(CodeUnavailable, "%s was cancelled", method)
	}
	p.logger.Error("handle a link request", "method", method, "error", err)
	return Errorf(CodeInternal, "%s failed", method)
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

func (p *Peer) withdraw(id string) bool {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.calls[id] == nil {
		return false
	}
	delete(p.calls, id)
	p.group.Go(func() {
		if err := p.write(context.Background(), frame{Kind: kindCancel, ID: id}); err != nil {
			p.logger.Debug("cancel a link request", "error", err)
		}
	})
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

func (p *Peer) write(ctx context.Context, message frame) error {
	encoded, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("encode a link frame: %w", err)
	}
	if err := p.takeTurn(ctx); err != nil {
		return err
	}
	defer func() { <-p.turn }()
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), writeTimeout)
	defer cancel()
	if err := p.connection.Write(ctx, websocket.MessageText, encoded); err != nil {
		_ = p.connection.CloseNow()
		return fmt.Errorf("write to the link: %w", err)
	}
	return nil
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

func (p *Peer) keepAlive(ctx context.Context, stop context.CancelFunc) {
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			ping, cancel := context.WithTimeout(ctx, writeTimeout)
			err := p.connection.Ping(ping)
			cancel()
			if err != nil {
				stop()
				return
			}
		}
	}
}

func errorOrNil(linkError *Error) error {
	if linkError == nil {
		return nil
	}
	return linkError
}
