package agent

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"tailscale.com/tstime"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	defaultAnswerTimeout = 10*time.Minute + answerMargin
	answerMargin         = 30 * time.Second
	askAgainAfter        = time.Second
	askingLimit          = 10
)

type hubLink struct {
	mutex   sync.Mutex
	current node.Caller
	changed chan struct{}
}

func newHubLink() *hubLink {
	return &hubLink{changed: make(chan struct{})}
}

func (h *hubLink) set(hub node.Caller) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.current = hub
	close(h.changed)
	h.changed = make(chan struct{})
}

func (h *hubLink) clear(hub node.Caller) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if h.current == hub {
		h.current = nil
	}
}

func (h *hubLink) wait(ctx context.Context) (node.Caller, error) {
	for {
		h.mutex.Lock()
		current, changed := h.current, h.changed
		h.mutex.Unlock()
		if current != nil {
			return current, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-changed:
		}
	}
}

func (h *hubLink) ask(ctx context.Context, written *outbox, asked nodelink.AgentApproval) (nodelink.AgentDecision, error) {
	last := written.lastNumber()
	for {
		hub, err := h.wait(ctx)
		if err != nil {
			return nodelink.AgentDecision{}, err
		}
		written.waitUntilConfirmed(ctx, last)
		var decision nodelink.AgentDecision
		err = hub.Call(ctx, nodelink.MethodAgentApproval, asked, &decision)
		if err == nil {
			return decision, nil
		}
		if ctx.Err() != nil {
			return nodelink.AgentDecision{}, ctx.Err()
		}
		if isRefusal(err) {
			return nodelink.AgentDecision{}, err
		}
		if !tstime.Sleep(ctx, askAgainAfter) {
			return nodelink.AgentDecision{}, ctx.Err()
		}
	}
}

func isRefusal(err error) bool {
	var refused *nodelink.Error
	if !errors.As(err, &refused) {
		return false
	}
	return refused.Code != nodelink.CodeUnavailable && refused.Code != nodelink.CodeInternal
}

func newApprovalID() (string, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return "", err
	}
	return id.String(), nil
}
