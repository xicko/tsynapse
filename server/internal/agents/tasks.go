package agents

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	mostTasks   = 100
	taskIDLimit = 200
	taskLimit   = 300
)

var taskStates = []string{nodelink.TaskPending, nodelink.TaskWorking, nodelink.TaskDone}

type AgentTask struct {
	Text  string `json:"text"`
	State string `json:"state" enum:"pending,working,done"`
}

type AgentTasks struct {
	Done  int64       `json:"done" doc:"How many tasks are done"`
	Total int64       `json:"total"`
	Now   string      `json:"now,omitempty" doc:"The task that the agent works on"`
	Items []AgentTask `json:"items,omitempty" nullable:"false" doc:"In the order of the agent. Only when one session is read"`
}

func keptTasks(row store.AgentSession) []nodelink.AgentTask {
	var kept []nodelink.AgentTask
	if json.Unmarshal(row.Tasks, &kept) != nil {
		return nil
	}
	return kept
}

func (c *change) takeTasks(told *nodelink.AgentTasks) error {
	if told == nil {
		return nil
	}
	kept := keptTasks(c.session)
	merged := mergedTasks(kept, *told)
	if slices.Equal(kept, merged) {
		return nil
	}
	if len(merged) == 0 {
		c.session.Tasks = nil
		return nil
	}
	encoded, err := json.Marshal(merged)
	if err != nil {
		return fmt.Errorf("encode the tasks of an agent: %w", err)
	}
	c.session.Tasks = encoded
	return nil
}

func (c *change) leaveDoneTasks() {
	if areDone(keptTasks(c.session)) {
		c.session.Tasks = nil
	}
}

func areDone(tasks []nodelink.AgentTask) bool {
	return !slices.ContainsFunc(tasks, func(task nodelink.AgentTask) bool { return task.State != nodelink.TaskDone })
}

func mergedTasks(kept []nodelink.AgentTask, told nodelink.AgentTasks) []nodelink.AgentTask {
	merged := slices.Clone(kept)
	if told.Whole {
		merged = nil
	}
	for _, task := range told.Items[:min(len(told.Items), mostTasks)] {
		task = nodelink.AgentTask{ID: shorten.To(storable(task.ID), taskIDLimit), Text: shorten.Line(task.Text, taskLimit), State: task.State}
		place := -1
		if task.ID != "" {
			place = slices.IndexFunc(merged, func(known nodelink.AgentTask) bool { return known.ID == task.ID })
		}
		switch {
		case task.State == nodelink.TaskRemoved && place >= 0:
			merged = slices.Delete(merged, place, place+1)
		case place >= 0:
			merged[place] = changedTask(merged[place], task)
		case task.Text != "" && task.State != nodelink.TaskRemoved:
			if !told.Whole && areDone(merged) {
				merged = nil
			}
			merged = append(merged, changedTask(nodelink.AgentTask{State: nodelink.TaskPending}, task))
		}
	}
	return merged[:min(len(merged), mostTasks)]
}

func changedTask(known, told nodelink.AgentTask) nodelink.AgentTask {
	known.ID = told.ID
	if told.Text != "" {
		known.Text = told.Text
	}
	if slices.Contains(taskStates, told.State) {
		known.State = told.State
	}
	return known
}

func tasksOf(row store.AgentSession, isWhole bool) *AgentTasks {
	kept := keptTasks(row)
	if len(kept) == 0 {
		return nil
	}
	tasks := &AgentTasks{Total: int64(len(kept))}
	for _, task := range kept {
		switch {
		case task.State == nodelink.TaskDone:
			tasks.Done++
		case task.State == nodelink.TaskWorking && tasks.Now == "":
			tasks.Now = task.Text
		}
		if isWhole {
			tasks.Items = append(tasks.Items, AgentTask{Text: task.Text, State: task.State})
		}
	}
	return tasks
}
