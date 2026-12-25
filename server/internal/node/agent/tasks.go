package agent

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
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

func wholeList(items []nodelink.AgentTask) nodelink.AgentTasks {
	list := nodelink.AgentTasks{Whole: true, Items: []nodelink.AgentTask{}}
	for _, item := range items {
		if item.Text != "" && len(list.Items) < mostListed {
			list.Items = append(list.Items, item)
		}
	}
	return list
}

func taskOf(id, text, state string) nodelink.AgentTask {
	return nodelink.AgentTask{ID: cut(id, nameLimit), Text: firstLine(text), State: taskStates[state]}
}

type listedTask struct {
	ID      string `json:"id"`
	TaskID  string `json:"taskId"`
	Subject string `json:"subject"`
	Content string `json:"content"`
	Status  string `json:"status"`
}

func (c *claudeConversation) notesTasks(started claudeStep, told json.RawMessage, output string) {
	list, isKnown := claudeTasksIn(started, told, output)
	if isKnown {
		c.report.tasks(list)
	}
}

func claudeTasksIn(started claudeStep, told json.RawMessage, output string) (nodelink.AgentTasks, bool) {
	var asked struct {
		listedTask
		Todos []listedTask `json:"todos"`
	}
	var answer struct {
		Success *bool         `json:"success"`
		Task    listedTask    `json:"task"`
		Tasks   *[]listedTask `json:"tasks"`
	}
	if json.Unmarshal(started.input, &asked) != nil {
		return nodelink.AgentTasks{}, false
	}
	hasChanged := strings.HasPrefix(output, claudeTaskChanged)
	if json.Unmarshal(told, &answer) == nil && answer.Success != nil {
		hasChanged = *answer.Success
	}
	switch {
	case started.tool == claudeTodos:
		return wholeList(claudeTasksOf(asked.Todos)), true
	case started.tool == claudeTaskNew:
		id := answer.Task.ID
		if made := claudeTaskMade.FindStringSubmatch(output); id == "" && made != nil {
			id = made[1]
		}
		return changedTask(taskOf(id, asked.Subject, "pending"))
	case started.tool == claudeTaskChange && hasChanged:
		return changedTask(taskOf(asked.TaskID, asked.Subject, asked.Status))
	case started.tool == claudeTaskList && answer.Tasks != nil:
		return wholeList(claudeTasksOf(*answer.Tasks)), true
	}
	return nodelink.AgentTasks{}, false
}

func claudeTasksOf(told []listedTask) []nodelink.AgentTask {
	var tasks []nodelink.AgentTask
	for _, task := range told {
		tasks = append(tasks, taskOf(task.ID, strings.TrimSpace(task.Subject+task.Content), task.Status))
	}
	return tasks
}

func changedTask(task nodelink.AgentTask) (nodelink.AgentTasks, bool) {
	hasChanged := task.ID != "" && (task.Text != "" || task.State != "")
	return nodelink.AgentTasks{Items: []nodelink.AgentTask{task}}, hasChanged
}

func (c *codexConversation) lists(params json.RawMessage) {
	var told struct {
		Plan []struct {
			Text   string `json:"step"`
			Status string `json:"status"`
		} `json:"plan"`
	}
	if json.Unmarshal(params, &told) != nil {
		return
	}
	var tasks []nodelink.AgentTask
	for _, step := range told.Plan {
		tasks = append(tasks, taskOf("", step.Text, step.Status))
	}
	c.run.report.tasks(wholeList(tasks))
}
