//go:build darwin || linux

package agent

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestClaudeStepsSayWhatTheyAreAbout(t *testing.T) {
	t.Parallel()
	folder := filepath.Join(t.TempDir(), "app")
	inside, outside := filepath.Join(folder, "src", "main.go"), filepath.Join(filepath.Dir(folder), "other.go")
	quoted := func(text string) string {
		encoded, err := json.Marshal(text)
		if err != nil {
			t.Fatal(err)
		}
		return string(encoded)
	}
	tests := map[string]struct {
		tool, input   string
		action, about string
	}{
		"a command":               {"Bash", `{"command":"make test","description":"Run them"}`, actionRun, "make test"},
		"several lines":           {"Bash", `{"command":"\n cat <<E\nhidden\nE"}`, actionRun, "cat <<E …"},
		"a file of the project":   {"Read", `{"limit":5,"file_path":` + quoted(inside) + `}`, actionRead, filepath.Join("src", "main.go")},
		"a file somewhere else":   {"Read", `{"file_path":` + quoted(outside) + `}`, actionRead, outside},
		"a relative path":         {"Edit", `{"file_path":"../x.go"}`, actionEdit, "../x.go"},
		"a notebook":              {"NotebookEdit", `{"notebook_path":"a.ipynb","new_source":"x"}`, actionEdit, "a.ipynb"},
		"the words of a search":   {"Grep", `{"path":"src","pattern":"func main"}`, actionSearch, "func main"},
		"a page":                  {"WebFetch", `{"prompt":"read","url":"https://example.com/a"}`, actionFetch, "https://example.com/a"},
		"a search on the web":     {"WebSearch", `{"query":"go diff"}`, actionSearch, "go diff"},
		"a helper":                {"Agent", `{"prompt":"long","description":"Look for tests"}`, actionTask, "Look for tests"},
		"a tool of a server":      {"mcp__db__ask", `{"limit":1,"query":"select 1"}`, actionOther, "select 1"},
		"a tool without words":    {"SomethingNew", `{"todos":[]}`, actionOther, ""},
		"a blank command":         {"Bash", `{"command":"  "}`, actionRun, ""},
		"input that is no object": {"Bash", `["ls"]`, actionRun, ""},
	}
	for name, test := range tests {
		report := &notedReport{}
		talk := claude{}.converse(run{report: report, directory: folder}, func(any) error { return nil })
		talk.receive([]byte(`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"` + test.tool + `","input":` + test.input + `}]}}`))
		talk.receive([]byte(`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"fine"}]}}`))
		want := step{call: "t1", tool: test.tool, action: test.action, about: test.about}
		if test.action == actionTask {
			want.starts = nodelink.AgentHelper{ID: "t1", Description: test.about, Task: "long"}
		}
		if len(report.steps) != 2 || report.steps[0] != want || report.steps[1] != want {
			t.Errorf("%s: steps = %+v, want %+v twice", name, report.steps, want)
		}
	}
}

func TestAResultWithoutItsToolKeepsTheCall(t *testing.T) {
	t.Parallel()
	report, talk, _ := converseWithClaude(t)
	talk.receive([]byte(`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"lost","content":"fine"}]}}`))
	if want := (step{call: "lost"}); len(report.steps) != 1 || report.steps[0] != want {
		t.Fatalf("steps = %+v, want %+v", report.steps, want)
	}
}

func TestCodexStepsSayWhatTheyAreAbout(t *testing.T) {
	t.Parallel()
	const read = `{"type":"read","command":"sed","name":"a.go","path":"/work/a.go"}`
	tests := map[string]struct {
		item          string
		action, about string
	}{
		"a wrapped command":       {`"type":"commandExecution","command":"/bin/zsh -lc 'go test ./... && echo '\\''ok'\\'''"`, actionRun, "go test ./... && echo 'ok'"},
		"double quotes":           {`"type":"commandExecution","command":"bash -lc \"echo \\\"$HOME\\\"\""`, actionRun, `echo "$HOME"`},
		"a plain command":         {`"type":"commandExecution","command":"make all"`, actionRun, "make all"},
		"another program with -c": {`"type":"commandExecution","command":"python -c 'print(1)'"`, actionRun, "python -c 'print(1)'"},
		"files that it read":      {`"type":"commandExecution","command":"x","commandActions":[` + read + `,` + read + `,{"type":"read","path":"/etc/hosts"}]`, actionRead, "a.go and 1 more"},
		"a search":                {`"type":"commandExecution","command":"x","commandActions":[{"type":"search","query":"main","path":null}]`, actionSearch, "main"},
		"a search without words":  {`"type":"commandExecution","command":"rg --files","commandActions":[{"type":"search","query":null}]`, actionRun, "rg --files"},
		"reading and more":        {`"type":"commandExecution","command":"cat a.go; rm a.go","commandActions":[` + read + `,{"type":"unknown","command":"rm a.go"}]`, actionRun, "cat a.go; rm a.go"},
		"one file":                {`"type":"fileChange","changes":[{"path":"/work/a.go","kind":{"type":"update"},"diff":""}]`, actionEdit, "a.go"},
		"several files":           {`"type":"fileChange","changes":[{"path":"/work/a.go"},{"path":"/x/b.go"},{"path":"c"}]`, actionEdit, "a.go and 2 more"},
		"a tool of a server":      {`"type":"mcpToolCall","server":"db","tool":"ask","arguments":{"query":"select 1"}`, actionOther, "select 1"},
		"a search on the web":     {`"type":"webSearch","query":"go diff","action":null`, actionSearch, "go diff"},
		"several searches":        {`"type":"webSearch","query":"","action":{"type":"search","query":null,"queries":["one","two"]}`, actionSearch, "one and 1 more"},
		"a page":                  {`"type":"webSearch","query":"","action":{"type":"openPage","url":"https://example.com"}`, actionFetch, "https://example.com"},
	}
	for name, test := range tests {
		b := converseWithCodex(t, run{policy: policyAsk, directory: "/work"})
		b.open()
		b.report.noted = nil
		b.receive(
			`{"method":"item/started","params":{"item":{"id":"i1","status":"inProgress",`+test.item+`}}}`,
			`{"method":"item/completed","params":{"item":{"id":"i1","status":"completed",`+test.item+`}}}`,
		)
		if len(b.report.steps) != 2 {
			t.Errorf("%s: steps = %+v", name, b.report.steps)
			continue
		}
		for _, got := range b.report.steps {
			if got.call != "i1" || got.action != test.action || got.about != test.about {
				t.Errorf("%s: step = %+v, want %s %q", name, got, test.action, test.about)
			}
		}
	}
}

func TestALongLineIsCutAndSaysSo(t *testing.T) {
	t.Parallel()
	if got := firstLine(strings.Repeat("é", aboutLimit)); got != strings.Repeat("é", aboutLimit/2)+" …" {
		t.Fatalf("got %q", got)
	}
	if event := (step{call: strings.Repeat("x", nameLimit+1), tool: "Bash"}).event("tool"); event.Call != "" {
		t.Fatal("a name of a call that is too long was cut, so it can meet another one")
	}
}

func TestBothAgentsReportStepsAndChanges(t *testing.T) {
	t.Parallel()
	inputs := map[string]string{
		claudeName: `{"file_path":"a.txt","old_string":"one","new_string":"two\nthree"}`,
		codexName:  `{"file_path":"a.txt","diff":"@@ -10,1 +10,2 @@\n-one\n+two\n+three\n"}`,
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			request := b.request(name, b.computer.Folder("app"), "use Edit "+inputs[name]+"\nuse Bash {\"command\":\"make\"}")
			request.ApprovalPolicy = policyEdit
			b.hub.set(func() {
				b.hub.answer = func(nodelink.AgentApproval) (nodelink.AgentDecision, error) { return nodelink.AgentDecision{}, nil }
			})
			var steps []nodelink.AgentEvent
			for _, event := range b.waitForState(b.start(request), stateIdle) {
				if event.Kind == "tool" || event.Kind == "result" {
					steps = append(steps, event)
				}
			}
			if len(steps) != 4 {
				t.Fatalf("got %d events, want 4", len(steps))
			}
			for index, want := range []struct{ action, about string }{{actionEdit, "a.txt"}, {actionRun, "make"}} {
				started, ended := steps[index*2], steps[index*2+1]
				if started.Call == "" || started.Call != ended.Call || started.Action != want.action || ended.About != want.about {
					t.Errorf("step %d is %+v and %+v", index, started, ended)
				}
			}
			want := nodelink.AgentChange{Kind: kindChange, Path: "a.txt", Added: 2, Removed: 1, Diff: "@@ -10,1 +10,2 @@\n-one\n+two\n+three"}
			if changes := steps[1].Changes; len(changes) != 1 || changes[0] != want {
				t.Errorf("changes = %+v, want %+v", changes, want)
			}
			if steps[0].Changes != nil || steps[3].Changes != nil || steps[3].Detail != "failed" {
				t.Errorf("a step without a change has one: %+v", steps)
			}
		})
	}
}
