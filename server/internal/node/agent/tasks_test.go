//go:build darwin || linux

package agent

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func tasksIn(events []nodelink.AgentEvent) []nodelink.AgentTasks {
	var told []nodelink.AgentTasks
	for _, event := range events {
		if event.Tasks != nil {
			told = append(told, *event.Tasks)
		}
	}
	return told
}

func (b *bench) wantTasks(id string, want ...nodelink.AgentTasks) {
	b.t.Helper()
	b.waitForRests(id, 1)
	if told := tasksIn(b.hub.received(id)); !reflect.DeepEqual(told, want) {
		b.t.Fatalf("the tasks are told as %+v, want %+v", told, want)
	}
}

func TestClaudeTellsItsTasks(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	todos := b.start(b.request(claudeName, b.computer.Folder("todos"), `use TodoWrite {"todos":[{"content":"Look around","status":"completed"},{"content":"Fix it","status":"in_progress","activeForm":"Fixing it"},{"content":" ","status":"pending"}]}`))
	b.wantTasks(todos, nodelink.AgentTasks{Whole: true, Items: []nodelink.AgentTask{{Text: "Look around", State: nodelink.TaskDone}, {Text: "Fix it", State: nodelink.TaskWorking}}})
	tasks := b.start(b.request(claudeName, b.computer.Folder("tasks"), strings.Join([]string{
		`use TaskCreate {"subject":"Look around","description":"Everywhere"}`,
		`use TaskCreate {"subject":"Fix it","description":""}`,
		`use TaskUpdate {"taskId":"1","status":"in_progress"}`,
		`use TaskUpdate {"taskId":"1","addBlocks":["2"]}`,
		`use TaskUpdate {"taskId":"404","status":"completed"}`,
		`use TaskUpdate {"taskId":"2","status":"deleted"}`,
	}, "\n")))
	b.wantTasks(tasks,
		nodelink.AgentTasks{Items: []nodelink.AgentTask{{ID: "1", Text: "Look around", State: nodelink.TaskPending}}},
		nodelink.AgentTasks{Items: []nodelink.AgentTask{{ID: "2", Text: "Fix it", State: nodelink.TaskPending}}},
		nodelink.AgentTasks{Items: []nodelink.AgentTask{{ID: "1", State: nodelink.TaskWorking}}},
		nodelink.AgentTasks{Items: []nodelink.AgentTask{{ID: "2", State: nodelink.TaskRemoved}}},
	)
	if steps := outline(b.hub.received(tasks)); !strings.Contains(strings.Join(steps, "\n"), "tool TaskCreate") {
		t.Fatalf("an older hub no longer sees the steps: %q", steps)
	}
}

func TestTheListOfAHelperStaysAStep(t *testing.T) {
	t.Parallel()
	for _, isHelper := range []bool{true, false} {
		report := &notedReport{}
		talk := &claudeConversation{run: run{report: report}, report: report, tools: map[string]claudeStep{}}
		talk.starts(claudeBlock{ID: "a", Name: claudeTodos, Input: json.RawMessage(`{"todos":[{"content":"Mine","status":"pending"}]}`)}, isHelper)
		talk.ends(claudeBlock{ToolUseID: "a", Content: json.RawMessage(`"ok"`)}, nil)
		if hasList := slices.Contains(report.noted, "tasks [{ Mine pending}]"); hasList == isHelper || report.steps[0].event("tool").IsTask == isHelper {
			t.Fatalf("for a helper (%t) the step is %+v and the report %q", isHelper, report.steps[0], report.noted)
		}
	}
}

func TestCodexTellsItsPlan(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request(codexName, b.computer.Folder("app"), `tasks [{"step":"Look around","status":"completed"},{"step":"Fix it","status":"inProgress"},{"step":"Test it","status":"pending"}]`))
	b.wantTasks(id, nodelink.AgentTasks{Whole: true, Items: []nodelink.AgentTask{
		{Text: "Look around", State: nodelink.TaskDone}, {Text: "Fix it", State: nodelink.TaskWorking}, {Text: "Test it", State: nodelink.TaskPending},
	}})
}

func TestTasksOfClaudeInEveryShape(t *testing.T) {
	t.Parallel()
	created := nodelink.AgentTasks{Items: []nodelink.AgentTask{{ID: "7", Text: "Fix it", State: nodelink.TaskPending}}}
	tests := map[string]struct {
		tool, input, told, output string
		want                      nodelink.AgentTasks
	}{
		"a created task with an answer":       {tool: claudeTaskNew, input: `{"subject":"Fix it"}`, told: `{"task":{"id":"7","subject":"Fix it"}}`, want: created},
		"a created task of a helper":          {tool: claudeTaskNew, input: `{"subject":"Fix it"}`, output: "Task #7 created successfully: Fix it", want: created},
		"a created task without a number":     {tool: claudeTaskNew, input: `{"subject":"Fix it"}`, output: "Done"},
		"a change that did not work":          {tool: claudeTaskChange, input: `{"taskId":"7","status":"completed"}`, told: `{"success":false}`, output: "Updated task #7"},
		"a change of the words":               {tool: claudeTaskChange, input: `{"taskId":"7","subject":"Fix all"}`, told: `{"success":true}`, want: nodelink.AgentTasks{Items: []nodelink.AgentTask{{ID: "7", Text: "Fix all"}}}},
		"an empty list":                       {tool: claudeTodos, input: `{"todos":[]}`, want: nodelink.AgentTasks{Whole: true, Items: []nodelink.AgentTask{}}},
		"the whole list after a new start":    {tool: claudeTaskList, input: `{}`, told: `{"tasks":[{"id":"7","subject":"Fix it","status":"pending"}]}`, want: nodelink.AgentTasks{Whole: true, Items: created.Items}},
		"the list as text alone":              {tool: claudeTaskList, input: `{}`, output: "#7 [pending] Fix it"},
		"something that nobody can read":      {tool: claudeTodos, input: `[]`},
		"a state that this version is new to": {tool: claudeTaskChange, input: `{"taskId":"7","status":"resting"}`, told: `{"success":true}`},
	}
	for name, test := range tests {
		started := claudeStep{step: step{tool: test.tool}, input: json.RawMessage(test.input)}
		got, isKnown := claudeTasksIn(started, json.RawMessage(test.told), test.output)
		if hasTasks := test.want.Items != nil; isKnown != hasTasks || isKnown && !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s: %+v %t, want %+v", name, got, isKnown, test.want)
		}
	}
}

func TestALongListOfTasksIsCut(t *testing.T) {
	t.Parallel()
	items := make([]nodelink.AgentTask, 2*mostListed)
	for index := range items {
		items[index] = taskOf("", strings.Repeat("a", 5_000), "pending")
	}
	if list := wholeList(items); len(list.Items) != mostListed || len(list.Items[0].Text) > aboutLimit+len(" …") {
		t.Fatalf("%d tasks with %d characters are told", len(list.Items), len(list.Items[0].Text))
	}
}
