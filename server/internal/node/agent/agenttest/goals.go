//go:build darwin || linux

package agenttest

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	goalActive   = "active"
	goalComplete = "complete"
	betweenTurns = 20 * time.Millisecond
)

type codexGoal struct {
	Objective string `json:"objective"`
	Status    string `json:"status"`
	CreatedAt int64  `json:"createdAt"`
}

func (m memory) goalPath() string {
	return m.path + ".goal"
}

func (m memory) goal() *codexGoal {
	content, err := os.ReadFile(m.goalPath())
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	must(err)
	var kept *codexGoal
	must(json.Unmarshal(content, &kept))
	return kept
}

func (m memory) keepGoal(goal *codexGoal) {
	encoded, err := json.Marshal(goal)
	must(err)
	must(os.WriteFile(m.goalPath(), encoded, 0o600))
}

type pursuer interface {
	reach(steps int, isIdle bool)
}

func pursue(actor actor, rest string) {
	pursuing, able := actor.(pursuer)
	if !able {
		must(errors.New("this agent has no goals"))
	}
	wanted, how, _ := strings.Cut(rest, " ")
	steps, err := strconv.Atoi(wanted)
	must(err)
	pursuing.reach(steps, how == "idly")
}

func (c *fakeCodex) reach(steps int, isIdle bool) {
	c.mutex.Lock()
	c.steps++
	now := c.steps
	c.mutex.Unlock()
	if !isIdle {
		looked := map[string]any{"type": "webSearch", "id": fmt.Sprintf("search_%d", now), "query": fmt.Sprintf("step %d", now)}
		c.item("item/started", looked)
		c.item("item/completed", looked)
	}
	c.tell(fmt.Sprintf("step %d as %s", now, c.current()))
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if goal := c.recalls().goal(); now >= steps && goal != nil {
		goal.Status = goalComplete
		c.recalls().keepGoal(goal)
		c.tellGoal(c.turnID)
	}
}

func (c *fakeCodex) tellGoal(turnID string) {
	c.emit(map[string]any{"method": "thread/goal/updated", "params": map[string]any{"threadId": c.threadID, "turnId": turnID, "goal": c.recalls().goal()}})
}

func (c *fakeCodex) directs(frame codexFrame) bool {
	var wanted struct {
		ThreadID  string  `json:"threadId"`
		Origin    string  `json:"origin"`
		Objective *string `json:"objective"`
		Status    string  `json:"status"`
	}
	must(json.Unmarshal(frame.Params, &wanted))
	known := codexMemory(wanted.ThreadID)
	goal := known.goal()
	switch frame.Method {
	case "thread/goal/get":
		c.emit(map[string]any{"id": frame.ID, "result": map[string]any{"goal": goal}})
		return true
	case "thread/goal/clear":
		c.emit(map[string]any{"id": frame.ID, "result": map[string]any{"cleared": goal != nil}})
		if goal != nil {
			known.keepGoal(nil)
			c.emit(map[string]any{"method": "thread/goal/cleared", "params": map[string]any{"threadId": wanted.ThreadID}})
		}
		return true
	case "thread/goal/set":
	default:
		return false
	}
	switch {
	case c.stiff, wanted.Origin != "user":
		c.emit(codexRefusal(frame.ID, "goals are turned off"))
		return true
	case wanted.Objective != nil && goal == nil:
		goal = &codexGoal{Objective: *wanted.Objective, CreatedAt: time.Now().UnixMicro()}
	case wanted.Objective != nil:
		goal.Objective = *wanted.Objective
	case goal == nil:
		c.emit(codexRefusal(frame.ID, "no goal exists"))
		return true
	}
	goal.Status = wanted.Status
	known.keepGoal(goal)
	c.emit(map[string]any{"id": frame.ID, "result": map[string]any{"goal": goal}})
	if c.threadID == wanted.ThreadID {
		c.tellGoal("")
		c.continues()
	}
	return true
}

func (c *fakeCodex) continues() {
	c.stays()
	var next *time.Timer
	next = time.AfterFunc(betweenTurns, func() {
		c.mutex.Lock()
		defer c.mutex.Unlock()
		if c.next == next {
			c.goesTowardGoal()
		}
	})
	c.next = next
}

func (c *fakeCodex) stays() {
	if c.next != nil {
		c.next.Stop()
		c.next = nil
	}
}

func (c *fakeCodex) goesTowardGoal() {
	if goal := c.recalls().goal(); c.turnID == "" && goal != nil && goal.Status == goalActive {
		c.beginTurn(goal.Objective, "")
	}
}

type claudeGoal struct {
	Type      string `json:"type"`
	Condition string `json:"condition"`
	IsMet     bool   `json:"met"`
	IsWord    bool   `json:"sentinel,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

func (c *fakeClaude) goal() *claudeGoal {
	var last *claudeGoal
	for _, line := range c.recalls().lines() {
		if line.Goal != nil {
			last = line.Goal
		}
	}
	if last == nil || last.IsMet {
		return nil
	}
	return last
}

func (c *fakeClaude) keepGoal(goal claudeGoal) {
	goal.Type = "goal_status"
	c.keep(remembered{Type: "attachment", Goal: &goal})
}

func (c *fakeClaude) pursues(text string) (kept, script, answer string) {
	wish, isGoal := strings.CutPrefix(text, "/goal")
	if !isGoal {
		return text, text, ""
	}
	wish = strings.TrimSpace(wish)
	goal := c.goal()
	kept = "<command-name>/goal</command-name> " + wish
	switch {
	case wish == "clear" && goal != nil:
		c.keepGoal(claudeGoal{Condition: goal.Condition, IsMet: true, IsWord: true})
		return kept, "", "Goal cleared: " + goal.Condition
	case goal == nil && (wish == "clear" || wish == ""):
		return kept, "", "No goal set"
	case wish == "":
		return kept, "", "Goal active: " + goal.Condition
	default:
		c.keepGoal(claudeGoal{Condition: wish, IsWord: true})
		return kept, wish, "Goal set: " + wish
	}
}

func (c *fakeClaude) goesTowardGoal(isLocal bool) {
	for goal := c.goal(); goal != nil && !isLocal && !c.ended && !c.isInterrupted(); goal = c.goal() {
		c.keepGoal(claudeGoal{Condition: goal.Condition, IsMet: c.hasReached, Reason: "looked"})
		if c.hasReached {
			return
		}
		c.emit(map[string]any{"type": "user", "isSynthetic": true, "message": map[string]any{"role": "user", "content": []any{map[string]any{
			"type": "text", "text": "Stop hook feedback:\n[" + goal.Condition + "]: looked",
		}}}})
		c.tellTimers()
		perform(c, goal.Condition)
	}
}

func (c *fakeClaude) reach(steps int, isIdle bool) {
	c.steps++
	if !isIdle {
		id := fmt.Sprintf("look_%d", c.steps)
		c.assistant(map[string]any{"type": "tool_use", "id": id, "name": "WebSearch", "input": map[string]any{"query": fmt.Sprintf("step %d", c.steps)}})
		c.emit(map[string]any{"type": "user", "parent_tool_use_id": nil, "message": map[string]any{"role": "user", "content": []any{
			map[string]any{"type": "tool_result", "tool_use_id": id, "content": "nothing found"},
		}}})
	}
	c.tell(fmt.Sprintf("step %d as %s", c.steps, c.current()))
	c.hasReached = c.steps >= steps
	time.Sleep(betweenTurns)
}

func PursuesGoal(program, conversation string) bool {
	if program == "codex" {
		goal := codexMemory(conversation).goal()
		return goal != nil && goal.Status == goalActive
	}
	return (&fakeClaude{sessionID: conversation}).goal() != nil
}

func (c *fakeClaude) shown() []string {
	return slices.DeleteFunc(append([]string{}, c.tools...), func(tool string) bool { return tool == "" })
}
