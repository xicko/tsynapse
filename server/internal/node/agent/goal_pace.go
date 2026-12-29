package agent

import (
	"fmt"
	"hash/maphash"
	"sync"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	goalTurnsWithoutNews = 8
	goalTurnsAtMost      = 100
	goalStepsKept        = 10_000
)

var goalSeed = maphash.MakeSeed()

type goalPace struct {
	mutex   sync.Mutex
	seen    map[uint64]struct{}
	hasNews bool
	idle    int
	turns   int
}

func (p *goalPace) meets(kind, tool, text string) {
	step := maphash.Comparable(goalSeed, [3]string{kind, tool, text})
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if _, isKnown := p.seen[step]; isKnown {
		return
	}
	if p.seen == nil || len(p.seen) >= goalStepsKept {
		p.seen = map[uint64]struct{}{}
	}
	p.seen[step] = struct{}{}
	p.hasNews = true
}

func (p *goalPace) begins() {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.idle, p.turns, p.hasNews = 0, 0, false
}

func (p *goalPace) ends() (why string) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.turns++
	p.idle++
	if p.hasNews {
		p.idle = 0
	}
	p.hasNews = false
	switch {
	case p.idle >= goalTurnsWithoutNews:
		return fmt.Sprintf("the agent stopped, because %d turns in a row brought nothing new toward the goal", p.idle)
	case p.turns >= goalTurnsAtMost:
		return fmt.Sprintf("the agent stopped after %d turns toward the goal", p.turns)
	default:
		return ""
	}
}

func (s *session) haltsGoal(text string) bool {
	why := s.pace.ends()
	if why == "" {
		return false
	}
	s.goal(nodelink.AgentGoal{Text: text, State: nodelink.GoalHalted})
	s.tells(why)
	return true
}
