package agent

import (
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	helperStarts = `{"type":"assistant","parent_tool_use_id":null,"message":{"content":[{"type":"tool_use","id":"call_a","name":"Agent","input":{"description":"Read the settings","prompt":"Read settings.json\nand report.","subagent_type":"Explore"}}]}}`
	helperBegan  = "tool Agent description: Read the settings\nprompt: Read settings.json\n  and report.\nsubagent_type: Explore"
	helperReads  = `{"type":"assistant","parent_tool_use_id":"call_a","subagent_type":"Explore","task_description":"Read the settings","message":{"content":[{"type":"tool_use","id":"r1","name":"Read","input":{"file_path":"settings.json"}}]}}`
	helperHasIt  = `{"type":"user","parent_tool_use_id":"call_a","message":{"content":[{"type":"tool_result","tool_use_id":"r1","content":"{}"}]}}`
	helperSays   = `{"type":"assistant","parent_tool_use_id":"call_a","message":{"content":[{"type":"text","text":"It is empty."}]}}`
	turnEnds     = `{"type":"result","subtype":"success","result":""}`

	helperLaunched = `{"type":"user","parent_tool_use_id":null,"tool_use_result":{"isAsync":true,"status":"async_launched","agentId":"a1"},"message":{"content":[{"type":"tool_result","tool_use_id":"call_a","content":[{"type":"text","text":"Async agent launched successfully. (This tool result is internal metadata)\nagentId: a1"}]}]}}`
	helperTask     = `{"type":"system","subtype":"task_started","task_id":"a1","tool_use_id":"call_a","description":"Read the settings","subagent_type":"Explore","is_backgrounded":true,"task_type":"local_agent","prompt":"Read settings.json\nand report."}`
	helperNotice   = `{"type":"system","subtype":"task_notification","task_id":"a1","tool_use_id":"call_a","status":"completed","summary":"It is empty."}`
)

func told(talk conversation, lines ...string) {
	for _, line := range lines {
		talk.receive([]byte(line))
	}
}

func TestAHelperOfClaudeKeepsItsStepsToItself(t *testing.T) {
	t.Parallel()
	report, talk, _ := converseWithClaude(t)
	told(talk, helperStarts,
		`{"type":"system","subtype":"task_started","task_id":"a1","tool_use_id":"call_a","description":"Read the settings","is_backgrounded":false,"task_type":"local_agent"}`,
		`{"type":"user","parent_tool_use_id":"call_a","message":{"content":[{"type":"text","text":"Read settings.json\nand report."}]}}`,
		helperReads, helperHasIt, helperSays,
		`{"type":"system","subtype":"task_notification","task_id":"a1","tool_use_id":"call_a","status":"completed","summary":"Read the settings"}`,
		`{"type":"user","parent_tool_use_id":null,"tool_use_result":{"status":"completed","agentId":"a1","content":[{"type":"text","text":"It is empty."}]},"message":{"content":[{"type":"tool_result","tool_use_id":"call_a","content":[{"type":"text","text":"It is empty."},{"type":"text","text":"agentId: a1"}]}]}}`,
		turnEnds,
	)
	wantNoted(t, report, helperBegan, "tool Read file_path: settings.json", "result Read {}", "helper call_a says It is empty.", "helper call_a finished",
		"result Agent It is empty.\nagentId: a1", "message ", "idle")
	begun := nodelink.AgentHelper{ID: "call_a", Description: "Read the settings", Kind: "Explore", Task: "Read settings.json\nand report."}
	if starts := report.steps[0]; starts.helper != "" || starts.starts != begun || starts.about != "Read the settings" {
		t.Errorf("the helper begins with %+v", starts)
	}
	for _, step := range report.steps[1:3] {
		if step.helper != "call_a" || step.call != "r1" {
			t.Errorf("a step of the helper is %+v", step)
		}
	}
	if returned := report.steps[3]; returned.helper != "" || returned.starts.ID != "call_a" {
		t.Errorf("the answer to the agent is %+v", returned)
	}
}

func TestAHelperInTheBackgroundOutlivesTheTurn(t *testing.T) {
	t.Parallel()
	report, talk, _ := converseWithClaude(t)
	told(talk, helperStarts, helperTask, helperLaunched, turnEnds)
	wantNoted(t, report, helperBegan, "behind 1", "result Agent "+launchedHelper, "message ", "idle")
	told(talk, helperReads, helperHasIt, helperSays, helperNotice, helperReads)
	wantNoted(t, report, "tool Read file_path: settings.json", "result Read {}", "helper call_a says It is empty.", "behind 0", "helper call_a finished",
		"tool Read file_path: settings.json")
	told(talk,
		`{"type":"system","subtype":"task_started","task_id":"a1","tool_use_id":"call_send","description":"Read the settings","is_backgrounded":true,"task_type":"local_agent","prompt":"Look again"}`,
		`{"type":"system","subtype":"task_notification","task_id":"a1","tool_use_id":"call_send","status":"stopped","summary":"Read the settings"}`,
		helperSays,
	)
	wantNoted(t, report, "behind 1", "helper call_a working task=Look again", "behind 0", "helper call_a stopped")
}

func TestAHelperEndsInEveryWay(t *testing.T) {
	t.Parallel()
	returns := func(content string, isError string) string {
		return `{"type":"user","parent_tool_use_id":null,"message":{"content":[{"type":"tool_result","tool_use_id":"call_a","content":"` + content + `","is_error":` + isError + `}]}}`
	}
	for name, test := range map[string]struct {
		lines []string
		want  string
	}{
		"its answer comes only with the result": {[]string{returns("All is well", "false")}, "helper call_a finished answer=All is well"},
		"its last words were not the answer":    {[]string{helperSays, helperReads, returns("All is well", "false")}, "helper call_a finished answer=All is well"},
		"its last words were the answer":        {[]string{helperSays, returns("It is empty.\\nagentId: a1", "false")}, "helper call_a finished"},
		"it failed":                             {[]string{returns("API error\\nmore", "true")}, "helper call_a failed reason=API error …"},
		"the owner stopped the turn":            {[]string{returns("[Request interrupted by user for tool use]", "true")}, "helper call_a stopped"},
		"the turn ended without a result":       {[]string{turnEnds}, "helper call_a stopped"},
		"the notice has the answer":             {[]string{helperTask, helperLaunched, helperNotice}, "helper call_a finished answer=It is empty."},
		"the notice comes before the result":    {[]string{helperTask, helperNotice, helperLaunched}, "helper call_a finished answer=It is empty."},
		"the notice tells of a failure": {
			[]string{helperTask, helperLaunched, strings.Replace(helperNotice, "completed", "failed", 1)}, "helper call_a failed reason=It is empty.",
		},
	} {
		report, talk, _ := converseWithClaude(t)
		told(talk, append([]string{helperStarts}, test.lines...)...)
		var ends []string
		for _, noted := range report.noted {
			if strings.HasPrefix(noted, "helper call_a") && !strings.Contains(noted, " says ") {
				ends = append(ends, noted)
			}
		}
		if len(ends) != 1 || ends[0] != test.want {
			t.Errorf("%s: %q, want %q", name, ends, test.want)
		}
	}
}

func TestAHelperOfAHelperBelongsToIt(t *testing.T) {
	t.Parallel()
	report, talk, _ := converseWithClaude(t)
	told(talk, helperStarts,
		`{"type":"assistant","parent_tool_use_id":"call_a","message":{"content":[{"type":"tool_use","id":"call_b","name":"Task","input":{"description":"Count","prompt":"Count"}}]}}`,
		`{"type":"assistant","parent_tool_use_id":"call_b","message":{"content":[{"type":"tool_use","id":"b1","name":"Bash","input":{"command":"wc"}}]}}`,
		`{"type":"user","parent_tool_use_id":"call_a","message":{"content":[{"type":"tool_result","tool_use_id":"call_b","content":"3"}]}}`,
	)
	if started := report.steps[1]; started.helper != "call_a" || started.starts.ID != "call_b" {
		t.Errorf("the second helper begins with %+v", started)
	}
	if step := report.steps[2]; step.helper != "call_b" {
		t.Errorf("its step is %+v", step)
	}
	if !slices.Contains(report.noted, "helper call_b finished answer=3") {
		t.Errorf("the second helper ends with %q", report.noted)
	}
}

func TestAHelperThatGoesOnAfterARestartIsFoundAgain(t *testing.T) {
	t.Parallel()
	for name, agentID := range map[string]string{"with its id": `"agent_id":"a1",`, "by what it is called": ""} {
		report, talk, _ := converseWithClaude(t)
		told(talk,
			`{"type":"system","subtype":"task_started","task_id":"a1","tool_use_id":"call_send","description":"Read the settings","is_backgrounded":true,"task_type":"local_agent","prompt":"Look again"}`,
			strings.Replace(helperSays, `"parent_tool_use_id"`, agentID+`"subagent_type":"Explore","task_description":"Read the settings","parent_tool_use_id"`, 1),
			turnEnds,
			strings.Replace(helperNotice, "call_a", "call_send", 1),
		)
		want := []string{
			"behind 1", "helper call_a working description=Read the settings kind=Explore task=Look again", "helper call_a says It is empty.", "message ", "idle", "behind 0", "helper call_a finished",
		}
		if !slices.Equal(report.noted, want) {
			t.Errorf("%s: %q, want %q", name, report.noted, want)
		}
	}
}

func TestASkillThatRunsAsAHelperEndsWithTheTurn(t *testing.T) {
	t.Parallel()
	report, talk, _ := converseWithClaude(t)
	told(talk,
		`{"type":"user","parent_tool_use_id":"forked-command-1","subagent_type":"general-purpose","message":{"content":[{"type":"text","text":"Check the docs"}]}}`,
		strings.Replace(helperSays, "call_a", "forked-command-1", 1), turnEnds,
	)
	wantNoted(t, report, "helper forked-command-1 working kind=general-purpose task=Check the docs", "helper forked-command-1 says It is empty.",
		"message ", "helper forked-command-1 finished", "idle")
}

func TestARequestSaysWhichHelperAsks(t *testing.T) {
	t.Parallel()
	_, talk, _ := converseWithClaude(t)
	requests := newClaudeRequests(0, nil)
	requests.knows(talk.helpers)
	told(talk, helperStarts, helperTask, helperReads)
	known := nodelink.AgentHelperName{Description: "Read the settings", Kind: "Explore"}
	for name, test := range map[string]struct {
		request permissionRequest
		want    *nodelink.AgentHelperName
	}{
		"by the id of the helper":   {permissionRequest{AgentID: "a1", AgentType: "Explore"}, &known},
		"by the step it asks for":   {permissionRequest{UseID: "r1"}, &known},
		"a helper nobody knows":     {permissionRequest{AgentID: "a9", AgentType: "Plan"}, &nodelink.AgentHelperName{Kind: "Plan"}},
		"the agent itself":          {permissionRequest{UseID: "call_x"}, nil},
		"the agent, from the hook":  {permissionRequest{}, nil},
		"the step that starts none": {permissionRequest{UseID: "call_a"}, nil},
	} {
		request := test.request
		request.Tool, request.Input, request.Folder = "Bash", []byte(`{"command":"make"}`), "/work"
		got := requests.asking(request)
		if (got.helper == nil) != (test.want == nil) || got.helper != nil && *got.helper != *test.want {
			t.Errorf("%s: %+v, want %+v", name, got.helper, test.want)
		}
		if plain := claudeAsking(request); got.repeat != plain.repeat || got.repeat == "" || got.summary != plain.summary {
			t.Errorf("%s: the request changed to %+v", name, got)
		}
	}
}

func TestARequestWaitsForTheNameOfItsHelper(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		_, talk, _ := converseWithClaude(t)
		began := time.Now()
		talk.helpers.awaits(t.Context(), "")
		if waited := time.Since(began); waited != 0 {
			t.Errorf("a request of the agent waited for %s", waited)
		}
		talk.helpers.awaits(t.Context(), "a9")
		if waited := time.Since(began); waited != namePatience*slowness {
			t.Errorf("a request of a helper nobody knows waited for %s", waited)
		}
		go func() {
			<-time.After(20 * time.Millisecond)
			told(talk, helperStarts, helperTask)
		}()
		began = time.Now()
		talk.helpers.awaits(t.Context(), "a1")
		if waited := time.Since(began); waited != 20*time.Millisecond {
			t.Errorf("the request waited for %s", waited)
		}
	})
}
