package agents

import (
	"sync"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/poke"
)

const waitingLimit = 200

type waiting struct {
	nodeID     string
	approvalID uuid.UUID
}

type waiter struct {
	request  waiting
	woken    chan struct{}
	replaced chan struct{}
}

type waiters struct {
	mutex   sync.Mutex
	current map[waiting]*waiter
	perNode map[string]int
}

func newWaiters() *waiters {
	return &waiters{current: map[waiting]*waiter{}, perNode: map[string]int{}}
}

func (w *waiters) join(request waiting) (*waiter, error) {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	earlier := w.current[request]
	switch {
	case earlier != nil:
		close(earlier.replaced)
	case w.perNode[request.nodeID] >= waitingLimit:
		return nil, errTooMany
	default:
		w.perNode[request.nodeID]++
	}
	joined := &waiter{request: request, woken: make(chan struct{}, 1), replaced: make(chan struct{})}
	w.current[request] = joined
	return joined, nil
}

func (w *waiters) leave(left *waiter) {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	nodeID := left.request.nodeID
	if w.current[left.request] != left {
		return
	}
	delete(w.current, left.request)
	w.perNode[nodeID]--
	if w.perNode[nodeID] == 0 {
		delete(w.perNode, nodeID)
	}
}

func (w *waiters) present(request waiting) bool {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	return w.current[request] != nil
}

func (w *waiters) wake(request waiting) {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	if current := w.current[request]; current != nil {
		poke.Send(current.woken)
	}
}
