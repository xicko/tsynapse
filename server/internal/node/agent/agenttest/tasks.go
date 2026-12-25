//go:build darwin || linux

package agenttest

import (
	"encoding/json"
	"errors"
	"fmt"
)

const WordsNobodyKnows = "All of this was written down"

var taskTools = []string{"TodoWrite", "TaskCreate", "TaskUpdate"}

type taskLister interface {
	list(plan json.RawMessage)
}

func listTasks(actor actor, plan json.RawMessage) {
	lister, able := actor.(taskLister)
	if !able {
		must(errors.New("this agent tells its tasks only through its tools"))
	}
	lister.list(plan)
}

func (c *fakeCodex) list(plan json.RawMessage) {
	c.send(map[string]any{"method": "turn/plan/updated", "params": map[string]any{
		"threadId": c.threadID, "turnId": c.turnID, "explanation": nil, "plan": plan,
	}})
}

func (c *fakeClaude) taskTold(tool string, input json.RawMessage) string {
	var task struct {
		ID      string `json:"taskId"`
		Subject string `json:"subject"`
	}
	must(json.Unmarshal(input, &task))
	c.mutex.Lock()
	defer c.mutex.Unlock()
	switch tool {
	case "TaskCreate":
		if task.Subject == WordsNobodyKnows {
			return WordsNobodyKnows
		}
		c.listed++
		return fmt.Sprintf("Task #%d created successfully: %s", c.listed, task.Subject)
	case "TaskUpdate":
		if task.ID == "404" {
			return "Task not found"
		}
		return fmt.Sprintf("Updated task #%s status", task.ID)
	default:
		return ""
	}
}
