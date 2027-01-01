package nodelink

import (
	"encoding/json"
	"sync"

	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	nameLimit    = 100
	answerLimit  = 256
	refusalLimit = 8 << 10
)

type limits struct {
	requests int
	bytes    int
	backlog  int
}

func limitsOf(method string) limits {
	switch method {
	case MethodTerminalOpen, MethodTerminalJoin, MethodTmuxAttach, MethodADBOpen, MethodADBJoin:
		return limits{requests: 256, bytes: 8 << 20, backlog: 1 << 20}
	case MethodExplorerThumbnail:
		return limits{requests: 256, bytes: 32 << 20, backlog: 64 << 10}
	case MethodADBScreen, MethodCameraWatch:
		return limits{requests: 16, bytes: 8 << 20, backlog: 8 << 20}
	case MethodAgentWatch:
		return limits{requests: 256, bytes: 8 << 20, backlog: 8 << 20}
	case MethodAgentApproval, MethodAgentCrew:
		return limits{requests: 256, bytes: 32 << 20, backlog: 64 << 10}
	case MethodAgentStart, MethodAgentSend, MethodAgentStartAttached, MethodAgentSendAttached, MethodAgentStartPlanned, MethodAgentStartWorktree, MethodAgentSendNext:
		return limits{requests: 32, bytes: 32 << 20, backlog: 64 << 10}
	case MethodAgentReadBuild, MethodADBInstall, MethodAgentInstallSimulated, MethodTerminalPicture:
		return limits{requests: 8, bytes: 1 << 20, backlog: 8 << 20}
	case MethodNotificationsMirrorBatch:
		return limits{requests: 2, bytes: 8 << 20, backlog: 64 << 10}
	default:
		return limits{requests: 32, bytes: 8 << 20, backlog: 64 << 10}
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
	bytes     int
	overrun   bool
}

func (r *room) enter(size int) bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if r.running >= r.limits.requests || r.answering >= answerLimit || r.bytes+size > r.limits.bytes {
		return false
	}
	r.running++
	r.bytes += size
	return true
}

func (r *room) finish(asked, answered int) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.running--
	r.answering++
	r.bytes += answered - asked
}

func (r *room) leave(answered int) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.answering--
	r.bytes -= answered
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
	poke.Send(r.news)
	return true
}

func (r *refusals) take() []refusal {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	taken := r.waiting
	r.waiting = nil
	return taken
}
