package agent

import (
	"cmp"
	"path/filepath"
	"slices"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/node"
)

func (e *Executor) Work(by node.Asker) []node.Work {
	running := e.running()
	slices.SortFunc(running, func(one, other *session) int { return cmp.Compare(one.id, other.id) })
	var work []node.Work
	for _, session := range running {
		what := session.atWork()
		switch {
		case what == "":
		case session.id == by.Agent:
			work = append(work, node.Work{What: "the agent that runs this command", Own: true})
		default:
			work = append(work, node.Work{What: what})
		}
	}
	return work
}

func (s *session) atWork() string {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	place := "in " + filepath.Base(s.directory)
	if uuid.Validate(filepath.Base(s.directory)) == nil {
		place = "on a question"
	}
	switch {
	case s.ending != "":
		return ""
	case len(s.asking) > 0:
		return "an agent that waits for an answer " + place
	case s.state == stateWorking:
		return "an agent at work " + place
	case s.background > 0:
		return "an agent with something in the background " + place
	default:
		return ""
	}
}
