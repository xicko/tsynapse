package agent

import (
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	mostListed = 100

	claudeTodos      = "TodoWrite"
	claudeTaskNew    = "TaskCreate"
	claudeTaskChange = "TaskUpdate"
	claudeTaskList   = "TaskList"

	claudeTaskChanged = "Updated task #"
)

var (
	claudeTaskTools = []string{claudeTodos, claudeTaskNew, claudeTaskChange, claudeTaskList}
	claudeTaskMade  = regexp.MustCompile(`^Task #(\S+) created successfully`)

	taskStates = map[string]string{
		"pending":     nodelink.TaskPending,
		"in_progress": nodelink.TaskWorking,
		"inProgress":  nodelink.TaskWorking,
		"completed":   nodelink.TaskDone,
		"deleted":     nodelink.TaskRemoved,
	}
)

func (s *session) tasks(told nodelink.AgentTasks) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.ending == "" {
		s.add(nodelink.AgentEvent{Kind: "state", Tasks: &told}, true)
	}
}

func (s *session) goal(now nodelink.AgentGoal) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.add(nodelink.AgentEvent{Kind: "state", Goal: &now}, true)
}

func wholeList(items []nodelink.AgentTask) (nodelink.AgentTasks, bool) {
	list := nodelink.AgentTasks{Whole: true, Items: []nodelink.AgentTask{}}
	for _, item := range items {
		if item.Text != "" && len(list.Items) < mostListed {
			list.Items = append(list.Items, item)
		}
	}
	isUnderstood := items != nil && (len(items) == 0 || len(list.Items) > 0)
	return list, isUnderstood
}

func taskOf(id, text, state string) nodelink.AgentTask {
	return nodelink.AgentTask{ID: shorten.Bytes(id, nameLimit), Text: firstLine(text), State: taskStates[state]}
}

type listedTask struct {
	ID      string `json:"id"`
	TaskID  string `json:"taskId"`
	Subject string `json:"subject"`
	Content string `json:"content"`
	Status  string `json:"status"`
}

func (c *claudeConversation) endsList(started claudeStep, told json.RawMessage, done stepResult) {
	list, isUnderstood := claudeTasksIn(started, told, done.output)
	isUnderstood = isUnderstood && !done.failed
	if started.waits {
		started.isTask = isUnderstood
		c.run.report.tool(started.step, started.arguments)
	}
	c.run.report.result(started.step, done)
	if isUnderstood && (list.Whole || len(list.Items) > 0) {
		c.run.report.tasks(list)
	}
}

func (c *claudeConversation) showsWaiting() {
	for _, id := range slices.Sorted(maps.Keys(c.tools)) {
		if started := c.tools[id]; started.waits {
			started.waits = false
			c.tools[id] = started
			c.run.report.tool(started.step, started.arguments)
		}
	}
}

func claudeTasksIn(started claudeStep, told json.RawMessage, output string) (nodelink.AgentTasks, bool) {
	var asked struct {
		listedTask
		Todos []listedTask `json:"todos"`
	}
	var answer struct {
		Success *bool        `json:"success"`
		Task    listedTask   `json:"task"`
		Tasks   []listedTask `json:"tasks"`
	}
	if json.Unmarshal(started.input, &asked) != nil {
		return nodelink.AgentTasks{}, false
	}
	isRead := json.Unmarshal(told, &answer) == nil
	hasChanged := strings.HasPrefix(output, claudeTaskChanged)
	if isRead && answer.Success != nil {
		hasChanged = *answer.Success
	}
	switch {
	case started.tool == claudeTodos:
		return wholeList(claudeTasksOf(asked.Todos))
	case started.tool == claudeTaskNew && strings.TrimSpace(asked.Subject) != "":
		id := answer.Task.ID
		if made := claudeTaskMade.FindStringSubmatch(output); id == "" && made != nil {
			id = made[1]
		}
		return changedTask(id, asked.Subject, "pending")
	case started.tool == claudeTaskChange && hasChanged:
		return changedTask(asked.TaskID, asked.Subject, asked.Status)
	case started.tool == claudeTaskList && isRead:
		return wholeList(claudeTasksOf(answer.Tasks))
	}
	return nodelink.AgentTasks{}, false
}

func claudeTasksOf(told []listedTask) []nodelink.AgentTask {
	if told == nil {
		return nil
	}
	tasks := make([]nodelink.AgentTask, 0, len(told))
	for _, task := range told {
		tasks = append(tasks, taskOf(task.ID, strings.TrimSpace(task.Subject+task.Content), task.Status))
	}
	return tasks
}

func changedTask(id, text, state string) (nodelink.AgentTasks, bool) {
	task := taskOf(id, text, state)
	if task.ID == "" || state != "" && task.State == "" {
		return nodelink.AgentTasks{}, false
	}
	if task.Text == "" && task.State == "" {
		return nodelink.AgentTasks{}, true
	}
	return nodelink.AgentTasks{Items: []nodelink.AgentTask{task}}, true
}

func (c *codexConversation) lists(params json.RawMessage) {
	var told struct {
		Plan []struct {
			Text   string `json:"step"`
			Status string `json:"status"`
		} `json:"plan"`
	}
	if json.Unmarshal(params, &told) != nil || told.Plan == nil {
		return
	}
	tasks := make([]nodelink.AgentTask, 0, len(told.Plan))
	for _, step := range told.Plan {
		tasks = append(tasks, taskOf("", step.Text, step.Status))
	}
	if list, isUnderstood := wholeList(tasks); isUnderstood {
		c.run.report.tasks(list)
	}
}
