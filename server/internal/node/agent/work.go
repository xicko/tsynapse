package agent

import (
	"cmp"
	"fmt"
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
	for _, folder := range e.clones.now() {
		work = append(work, node.Work{What: fmt.Sprintf("the clone of a project into %s", folder)})
	}
	return work
}

func (s *session) atWork() string {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	folder := filepath.Base(s.directory)
	isQuestion := uuid.Validate(folder) == nil
	switch {
	case s.ending != "":
		return ""
	case len(s.asking) > 0 && isQuestion:
		return "an agent that waits for an answer on a question"
	case len(s.asking) > 0:
		return fmt.Sprintf("an agent that waits for an answer in %s", folder)
	case s.state == stateWorking && isQuestion:
		return "an agent at work on a question"
	case s.state == stateWorking:
		return fmt.Sprintf("an agent at work in %s", folder)
	case s.background > 0 && isQuestion:
		return "an agent with something in the background on a question"
	case s.background > 0:
		return fmt.Sprintf("an agent with something in the background in %s", folder)
	default:
		return ""
	}
}
