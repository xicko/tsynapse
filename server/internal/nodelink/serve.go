package nodelink

import (
	"context"
	"encoding/json"
	"errors"
)

var (
	errRepeatedID = errors.New("the other side used the id of a request again before it was answered")
	errFlooded    = errors.New("the other side sends requests without reading the answers")
)

type serving struct {
	id     string
	method string
	body   json.RawMessage
	stream *Stream
	cancel context.CancelFunc
}

func (p *Peer) serve(ctx context.Context, received frame) error {
	handle, found := p.handlers[received.Method]
	if !found {
		return p.refuse(received.ID, Errorf(CodeUnknownMethod, "%s is not supported here", received.Method))
	}
	if p.served(received.ID) != nil {
		return errRepeatedID
	}
	room := p.rooms[received.Method]
	if !room.enter(heldBy(received.Body)) {
		if room.firstOverrun() {
			p.logger.Warn("a link sends more requests than it may", "method", received.Method)
		}
		return p.refuse(received.ID, Errorf(CodeUnavailable, "too many %s requests at the same time, try again when one ends", received.Method))
	}
	ctx, cancel := context.WithCancel(ctx)
	request := &serving{
		id:     received.ID,
		method: received.Method,
		body:   received.Body,
		stream: newStream(p, received.ID, room.limits.backlog),
		cancel: cancel,
	}
	p.mutex.Lock()
	p.serving[request.id] = request
	p.mutex.Unlock()
	p.group.Go(func() {
		defer cancel()
		asked := heldBy(request.body)
		if err := p.answer(room, asked, p.handle(ctx, request, handle)); err != nil {
			p.logger.Debug("answer a link request", "method", request.method, "error", err)
		}
	})
	return nil
}

func (p *Peer) answer(room *room, asked int, response frame) error {
	answer, err := json.Marshal(response)
	room.finish(asked, heldBy(answer))
	if err == nil {
		err = p.takeTurn(context.Background())
	}
	room.leave(heldBy(answer))
	if err != nil {
		return err
	}
	return p.writeInTurn(context.Background(), answer)
}

func (p *Peer) handle(ctx context.Context, request *serving, handle Handler) frame {
	body := request.body
	request.body = nil
	result, err := handle(ctx, body, request.stream)
	p.mutex.Lock()
	delete(p.serving, request.id)
	p.mutex.Unlock()
	request.stream.finish(nil, nil)
	request.stream.discard()

	response := frame{Kind: kindResponse, ID: request.id}
	if err == nil {
		response.Body, err = json.Marshal(result)
	}
	if err != nil {
		response.Error = p.publicError(request.method, err)
	}
	return response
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

func (p *Peer) served(id string) *serving {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return p.serving[id]
}

func (p *Peer) refuse(id string, reason *Error) error {
	if !p.refusals.add(refusal{id: id, reason: reason}) {
		return errFlooded
	}
	return nil
}

func (p *Peer) sendRefusals(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-p.refusals.news:
		}
		for _, refused := range p.refusals.take() {
			if !p.tell(frame{Kind: kindResponse, ID: refused.id, Error: refused.reason}) {
				return
			}
		}
	}
}
