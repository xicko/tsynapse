//go:build darwin || linux

package agent

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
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
	if shown := shownSteps(b.hub.received(tasks)); !slices.Equal(shown, []string{"tool TaskUpdate", "result TaskUpdate Task not found"}) {
		t.Fatalf("beside the list the timeline has %q", shown)
	}
}

func shownSteps(received []nodelink.AgentEvent) []string {
	var shown []string
	for _, event := range received {
		switch {
		case event.IsTask:
		case event.Kind == "tool":
			shown = append(shown, "tool "+event.Tool)
		case event.Kind == "result":
			shown = append(shown, "result "+event.Tool+" "+event.Text)
		}
	}
	return shown
}

func TestWordsThatNobodyKnowsBecomeANormalStepAndTheListStays(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request(claudeName, b.computer.Folder("words"), strings.Join([]string{
		`use TaskCreate {"subject":"Look around"}`,
		`use TaskCreate {"subject":"` + agenttest.WordsNobodyKnows + `"}`,
		`use TodoWrite {"todos":[{"title":"Another name for the words"}]}`,
		`use TodoWrite {"tasks":[]}`,
		`use TaskUpdate {"taskId":"1","status":"resting"}`,
		`use TaskUpdate {"taskId":"1","status":"completed"}`,
	}, "\n")))
	b.wantTasks(id,
		nodelink.AgentTasks{Items: []nodelink.AgentTask{{ID: "1", Text: "Look around", State: nodelink.TaskPending}}},
		nodelink.AgentTasks{Items: []nodelink.AgentTask{{ID: "1", State: nodelink.TaskDone}}},
	)
	want := []string{
		"tool TaskCreate", "result TaskCreate " + agenttest.WordsNobodyKnows,
		"tool TodoWrite", "result TodoWrite TodoWrite finished",
		"tool TodoWrite", "result TodoWrite TodoWrite finished",
		"tool TaskUpdate", "result TaskUpdate Updated task #1 status",
	}
	if shown := shownSteps(b.hub.received(id)); !slices.Equal(shown, want) {
		t.Fatalf("the timeline has %q, want %q", shown, want)
	}
}

func taskTalk() (*claudeConversation, *notedReport) {
	report := &notedReport{}
	return &claudeConversation{run: run{report: report}, report: report, tools: map[string]claudeStep{}, helpers: newClaudeHelpers(report)}, report
}

func TestTheListOfAHelperStaysAStep(t *testing.T) {
	t.Parallel()
	for _, helper := range []string{"t1", ""} {
		isHelper := helper != ""
		talk, report := taskTalk()
		talk.starts(claudeBlock{ID: "a", Name: claudeTodos, Input: json.RawMessage(`{"todos":[{"content":"Mine","status":"pending"}]}`)}, helper)
		talk.ends(claudeBlock{ToolUseID: "a", Content: json.RawMessage(`"ok"`)}, nil, helper)
		if hasList := slices.Contains(report.noted, "tasks [{ Mine pending}]"); hasList == isHelper || report.steps[0].event("tool").IsTask == isHelper {
			t.Fatalf("for a helper (%t) the step is %+v and the report %q", isHelper, report.steps[0], report.noted)
		}
	}
}

func TestATaskToolWithoutAnAnswerIsShownWhenTheTurnEnds(t *testing.T) {
	t.Parallel()
	talk, report := taskTalk()
	talk.starts(claudeBlock{ID: "a", Name: claudeTodos, Input: json.RawMessage(`{"todos":[{"content":"Mine","status":"pending"}]}`)}, "")
	if len(report.steps) != 0 {
		t.Fatalf("the step was told before its answer: %q", report.noted)
	}
	talk.showsWaiting()
	talk.showsWaiting()
	talk.ends(claudeBlock{ToolUseID: "a", Content: json.RawMessage(`"ok"`)}, nil, "")
	kinds := make([]string, len(report.noted))
	for index, noted := range report.noted {
		kinds[index], _, _ = strings.Cut(noted, " ")
	}
	if !slices.Equal(kinds, []string{"tool", "result", "tasks"}) || slices.ContainsFunc(report.steps, func(told step) bool { return told.isTask }) {
		t.Fatalf("the report has %q with the steps %+v", report.noted, report.steps)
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

func TestAPlanThatNobodyCanReadChangesNothing(t *testing.T) {
	t.Parallel()
	report := &notedReport{}
	talk := &codexConversation{run: run{report: report}}
	for _, params := range []string{``, `[]`, `{}`, `{"plan":null}`, `{"plan":"words"}`, `{"plan":[{"title":"Look around"}]}`} {
		talk.lists(json.RawMessage(params))
	}
	if len(report.noted) != 0 {
		t.Fatalf("the report has %q", report.noted)
	}
	talk.lists(json.RawMessage(`{"plan":[]}`))
	if !slices.Equal(report.noted, []string{"tasks []"}) {
		t.Fatalf("an empty plan is told as %q", report.noted)
	}
}

func TestTasksOfClaudeInEveryShape(t *testing.T) {
	t.Parallel()
	created := nodelink.AgentTasks{Items: []nodelink.AgentTask{{ID: "7", Text: "Fix it", State: nodelink.TaskPending}}}
	nothing := &nodelink.AgentTasks{}
	tests := map[string]struct {
		tool, input, told, output string
		want                      *nodelink.AgentTasks
	}{
		"a created task with an answer":       {tool: claudeTaskNew, input: `{"subject":"Fix it"}`, told: `{"task":{"id":"7","subject":"Fix it"}}`, want: &created},
		"a created task of a helper":          {tool: claudeTaskNew, input: `{"subject":"Fix it"}`, output: "Task #7 created successfully: Fix it", want: &created},
		"a created task without a number":     {tool: claudeTaskNew, input: `{"subject":"Fix it"}`, output: "Done"},
		"a created task without words":        {tool: claudeTaskNew, input: `{"title":"Fix it"}`, output: "Task #7 created successfully"},
		"a change that did not work":          {tool: claudeTaskChange, input: `{"taskId":"7","status":"completed"}`, told: `{"success":false}`, output: "Updated task #7"},
		"a change in words nobody knows":      {tool: claudeTaskChange, input: `{"taskId":"7","status":"completed"}`, told: `"Changed"`, output: "Changed"},
		"a change of the words":               {tool: claudeTaskChange, input: `{"taskId":"7","subject":"Fix all"}`, told: `{"success":true}`, want: &nodelink.AgentTasks{Items: []nodelink.AgentTask{{ID: "7", Text: "Fix all"}}}},
		"a change that the list does not say": {tool: claudeTaskChange, input: `{"taskId":"7","addBlocks":["8"]}`, output: "Updated task #7", want: nothing},
		"a change of something else":          {tool: claudeTaskChange, input: `{"task":"7","status":"completed"}`, output: "Updated task #7"},
		"an empty list":                       {tool: claudeTodos, input: `{"todos":[]}`, want: &nodelink.AgentTasks{Whole: true, Items: []nodelink.AgentTask{}}},
		"a list under another name":           {tool: claudeTodos, input: `{"tasks":[{"content":"Fix it"}]}`},
		"a list with other names":             {tool: claudeTodos, input: `{"todos":[{"title":"Fix it"}]}`},
		"the whole list after a new start":    {tool: claudeTaskList, input: `{}`, told: `{"tasks":[{"id":"7","subject":"Fix it","status":"pending"}]}`, want: &nodelink.AgentTasks{Whole: true, Items: created.Items}},
		"the whole list with other numbers":   {tool: claudeTaskList, input: `{}`, told: `{"tasks":[{"id":7,"subject":"Fix it","status":"pending"}]}`},
		"the list as text alone":              {tool: claudeTaskList, input: `{}`, output: "#7 [pending] Fix it"},
		"something that nobody can read":      {tool: claudeTodos, input: `[]`},
		"a state that this version is new to": {tool: claudeTaskChange, input: `{"taskId":"7","status":"resting"}`, told: `{"success":true}`},
	}
	for name, test := range tests {
		started := claudeStep{step: step{tool: test.tool}, input: json.RawMessage(test.input)}
		got, isUnderstood := claudeTasksIn(started, json.RawMessage(test.told), test.output)
		if isUnderstood != (test.want != nil) || isUnderstood && !reflect.DeepEqual(got, *test.want) {
			t.Errorf("%s: %+v %t, want %+v", name, got, isUnderstood, test.want)
		}
	}
}

func TestALongListOfTasksIsCut(t *testing.T) {
	t.Parallel()
	items := make([]nodelink.AgentTask, 2*mostListed)
	for index := range items {
		items[index] = taskOf("", strings.Repeat("a", 5_000), "pending")
	}
	if list, _ := wholeList(items); len(list.Items) != mostListed || len(list.Items[0].Text) > aboutLimit+len(" …") {
		t.Fatalf("%d tasks with %d characters are told", len(list.Items), len(list.Items[0].Text))
	}
}
