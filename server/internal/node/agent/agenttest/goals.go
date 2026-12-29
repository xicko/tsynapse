//go:build darwin || linux

package agenttest

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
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
}

type codexAim struct {
	goal  *codexGoal
	steps int
}

type pursuer interface {
	reach(steps int)
}

func pursue(actor actor, rest string) {
	pursuing, able := actor.(pursuer)
	if !able {
		must(errors.New("this agent has no goals"))
	}
	steps, err := strconv.Atoi(rest)
	must(err)
	pursuing.reach(steps)
}

func (c *fakeCodex) reach(steps int) {
	c.mutex.Lock()
	c.aim.steps++
	now := c.aim.steps
	c.mutex.Unlock()
	c.tell(fmt.Sprintf("step %d as %s", now, c.current()))
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if now >= steps && c.aim.goal != nil {
		c.aim.goal.Status = goalComplete
		c.tellGoal(c.turnID)
	}
}

func (c *fakeCodex) tellGoal(turnID string) {
	c.emit(map[string]any{"method": "thread/goal/updated", "params": map[string]any{"threadId": c.threadID, "turnId": turnID, "goal": c.aim.goal}})
}

func (c *fakeCodex) directs(frame codexFrame) bool {
	var wanted struct {
		Origin    string  `json:"origin"`
		Objective *string `json:"objective"`
		Status    string  `json:"status"`
	}
	must(json.Unmarshal(frame.Params, &wanted))
	switch frame.Method {
	case "thread/goal/get":
		c.emit(map[string]any{"id": frame.ID, "result": map[string]any{"goal": c.aim.goal}})
		return true
	case "thread/goal/clear":
		c.emit(map[string]any{"id": frame.ID, "result": map[string]any{"cleared": c.aim.goal != nil}})
		if c.aim.goal != nil {
			c.aim.goal = nil
			c.emit(map[string]any{"method": "thread/goal/cleared", "params": map[string]any{"threadId": c.threadID}})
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
	case wanted.Objective != nil:
		c.aim.goal = &codexGoal{Objective: *wanted.Objective}
	case c.aim.goal == nil:
		c.emit(codexRefusal(frame.ID, "no goal exists"))
		return true
	}
	c.aim.goal.Status = wanted.Status
	c.emit(map[string]any{"id": frame.ID, "result": map[string]any{"goal": c.aim.goal}})
	c.tellGoal("")
	c.continues()
	return true
}

func (c *fakeCodex) continues() {
	time.AfterFunc(betweenTurns, func() {
		c.mutex.Lock()
		defer c.mutex.Unlock()
		if c.turnID == "" && c.aim.goal != nil && c.aim.goal.Status == goalActive {
			c.beginTurn(c.aim.goal.Objective)
		}
	})
}
