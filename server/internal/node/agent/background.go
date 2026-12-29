package agent

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	defaultWorkLimit = 24 * time.Hour
	leavingTime      = 5 * time.Second
	mostTasks        = 1000

	longIdleReason = "nobody sent a message for a long time"
)

func (s *session) runsBehind(count int) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	running := int64(min(count, mostTasks))
	if s.ending != "" || running == s.background {
		return
	}
	s.background = running
	s.add(nodelink.AgentEvent{Kind: "state", Background: &running}, true)
	if running == 0 && s.state == stateIdle {
		s.idleTimer.Reset(s.timing.idle)
	}
}

func (s *session) tellOfLostWork() {
	if s.background == 0 {
		return
	}
	reason, none := s.reason, int64(0)
	if reason == "" {
		reason = endedReason
	}
	s.add(nodelink.AgentEvent{Kind: "state", Background: &none, Detail: fmt.Sprintf("%s ended, because %s", tasks(s.background), reason)}, true)
	s.background = 0
}

func tasks(count int64) string {
	if count == 1 {
		return "1 background task"
	}
	return fmt.Sprintf("%d background tasks", count)
}

func (s *session) closeIdle() {
	s.mutex.Lock()
	isIdle := s.state == stateIdle && s.ending == ""
	left := s.timing.work - clock.AwakeSince(s.idleSince)
	switch {
	case !isIdle:
	case len(s.asking) > 0, s.sites.IsLookedAt(s.id, s.timing.idle):
		isIdle = false
		s.idleTimer.Reset(s.timing.idle)
	case s.comesBackSoon(time.Now()):
		isIdle = false
		s.idleTimer.Reset(s.timing.idle)
	case s.background > 0 && left > 0:
		isIdle = false
		s.idleTimer.Reset(min(left, s.timing.idle))
	default:
		s.ending, s.reason = stateIdle, longIdleReason
	}
	process := s.process
	s.mutex.Unlock()
	if isIdle {
		process.leave()
		s.end(stateIdle, "")
	}
}

func (p *process) leave() {
	p.closeInput()
	select {
	case <-p.exited:
	case <-time.After(leavingTime):
	}
}

type openWork struct {
	told int
}

func (o *openWork) tell(count int, report reporter) {
	if count != o.told {
		o.told = count
		report.runsBehind(count)
	}
}

type claudeTasks struct {
	openWork
	live    map[string]bool
	hasList bool
}

type claudeTask struct {
	ID          string `json:"task_id"`
	UseID       string `json:"tool_use_id"`
	Type        string `json:"task_type"`
	Description string `json:"description"`
	Prompt      string `json:"prompt"`
	Status      string `json:"status"`
	Summary     string `json:"summary"`
	Ambient     bool   `json:"ambient"`
	Background  *bool  `json:"is_backgrounded"`
}

func (t claudeTask) isBehind() bool {
	return t.Background != nil && *t.Background
}

func (t *claudeTasks) follow(subtype string, line []byte, report reporter) {
	var told struct {
		claudeTask
		Tasks []claudeTask `json:"tasks"`
	}
	isList := subtype == "background_tasks_changed"
	isSingle := (subtype == "task_started" || subtype == "task_notification") && !t.hasList
	if !isList && !isSingle || json.Unmarshal(line, &told) != nil {
		return
	}
	if t.live == nil || isList {
		t.live = map[string]bool{}
	}
	switch {
	case isList:
		t.hasList = true
		for _, task := range told.Tasks {
			if !task.Ambient {
				t.live[task.ID] = true
			}
		}
	case subtype == "task_notification":
		delete(t.live, told.ID)
	case !told.Ambient && (told.Background == nil || *told.Background) && len(t.live) < mostTasks:
		t.live[told.ID] = true
	}
	t.tell(len(t.live), report)
}

func (c *codexConversation) follows(itemID string, isOpen bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if isOpen {
		c.open[itemID] = true
		return
	}
	delete(c.open, itemID)
	c.tellsBehind()
}

func (c *codexConversation) tellsBehind() {
	if c.turnID == "" {
		c.behind.tell(len(c.open)+c.helpers.atWork(), c.run.report)
	}
}
