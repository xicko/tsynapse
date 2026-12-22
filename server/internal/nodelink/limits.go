package nodelink

import (
	"encoding/json"
	"sync"
)

const (
	nameLimit    = 100
	answerLimit  = 256
	refusalLimit = 8 << 10
)

type limits struct {
	requests int
	bodies   int
	backlog  int
}

func limitsOf(method string) limits {
	switch method {
	case MethodTerminalOpen:
		return limits{requests: 256, bodies: 8 << 20, backlog: 1 << 20}
	case MethodAgentApproval:
		return limits{requests: 256, bodies: 32 << 20, backlog: 64 << 10}
	case MethodAgentStart, MethodAgentSend:
		return limits{requests: 32, bodies: 32 << 20, backlog: 64 << 10}
	default:
		return limits{requests: 32, bodies: 8 << 20, backlog: 64 << 10}
	}
}

func heldBy(body json.RawMessage) int {
	return cap(body)
}

type room struct {
	limits limits

	mutex     sync.Mutex
	running   int
	answering int
	bodies    int
	overrun   bool
}

func (r *room) enter(size int) bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if r.running >= r.limits.requests || r.answering >= answerLimit || r.bodies+size > r.limits.bodies {
		return false
	}
	r.running++
	r.bodies += size
	return true
}

func (r *room) finish(size int) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.running--
	r.bodies -= size
	r.answering++
}

func (r *room) leave() {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.answering--
}

func (r *room) firstOverrun() bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	first := !r.overrun
	r.overrun = true
	return first
}

type refusal struct {
	id     string
	reason *Error
}

type refusals struct {
	mutex   sync.Mutex
	waiting []refusal
	news    chan struct{}
}

func newRefusals() *refusals {
	return &refusals{news: make(chan struct{}, 1)}
}

func (r *refusals) add(refused refusal) bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if len(r.waiting) >= refusalLimit {
		return false
	}
	r.waiting = append(r.waiting, refused)
	select {
	case r.news <- struct{}{}:
	default:
	}
	return true
}

func (r *refusals) take() []refusal {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	taken := r.waiting
	r.waiting = nil
	return taken
}
