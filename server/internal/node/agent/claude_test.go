package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestNoPolicySkipsPermissionChecks(t *testing.T) {
	t.Parallel()
	forbidden := []string{"bypassPermissions", "dontAsk", "dangerously", "danger-full-access", "acceptForSession", `"defaultMode"`}
	for _, policy := range policies {
		launched, err := claude{}.launch(run{sessionID: "id", program: "/bin/claude", policy: policy, requests: newClaudeRequests(time.Hour, nil)})
		if err != nil {
			t.Fatal(err)
		}
		launched.close()
		arguments := strings.Join(launched.arguments, " ")
		for _, word := range forbidden {
			if strings.Contains(arguments, word) {
				t.Errorf("%s passes %s", policy, word)
			}
		}
		if hasHook := strings.Contains(arguments, permissionEvent); hasHook == (policy == policyReadOnly) {
			t.Errorf("%s: a request can reach a person = %v", policy, hasHook)
		}
		if bringsTimersBack := !slices.Contains(launched.environment, claudeNoTimers); bringsTimersBack == (policy == policyReadOnly) {
			t.Errorf("%s: a round can begin without the hub = %v", policy, bringsTimersBack)
		}
		limits, err := json.Marshal(codexPolicies[policy])
		if err != nil {
			t.Fatal(err)
		}
		for _, word := range forbidden {
			if strings.Contains(string(limits), word) {
				t.Errorf("%s passes %s to codex", policy, word)
			}
		}
	}
	for _, provider := range providers() {
		for _, policy := range []string{"", "bypassPermissions", "never"} {
			if launched, err := provider.launch(run{policy: policy, program: "/bin/agent", requests: newClaudeRequests(time.Hour, nil)}); err == nil {
				launched.close()
				t.Errorf("%s started with the policy %q", provider.name(), policy)
			}
		}
	}
}

func TestTheDeskAnswersOnlyItsAgent(t *testing.T) {
	t.Parallel()
	asked := 0
	opened, err := openDesk(run{requests: newClaudeRequests(time.Hour, func(context.Context, asking) nodelink.AgentDecision {
		asked++
		return nodelink.AgentDecision{Allowed: true}
	})})
	if err != nil {
		t.Fatal(err)
	}
	defer opened.close()
	valid := `{"hook_event_name":"PermissionRequest","tool_name":"Bash","tool_input":{"command":"ls"}}`
	tests := map[string]struct {
		method string
		path   string
		body   string
		change func(*http.Request)
		status int
	}{
		"valid":         {http.MethodPost, deskPath, valid, nil, http.StatusOK},
		"no token":      {http.MethodPost, deskPath, valid, func(r *http.Request) { r.Header.Del("Authorization") }, http.StatusForbidden},
		"wrong token":   {http.MethodPost, deskPath, valid, func(r *http.Request) { r.Header.Set("Authorization", "Bearer nope") }, http.StatusForbidden},
		"a website":     {http.MethodPost, deskPath, valid, func(r *http.Request) { r.Header.Set("Origin", "https://example.com") }, http.StatusForbidden},
		"another host":  {http.MethodPost, deskPath, valid, func(r *http.Request) { r.Host = "example.com" }, http.StatusForbidden},
		"another path":  {http.MethodPost, "/", valid, nil, http.StatusNotFound},
		"a read":        {http.MethodGet, deskPath, "", nil, http.StatusNotFound},
		"broken body":   {http.MethodPost, deskPath, "{", nil, http.StatusBadRequest},
		"another event": {http.MethodPost, deskPath, strings.Replace(valid, "PermissionRequest", "PreToolUse", 1), nil, http.StatusBadRequest},
		"no tool":       {http.MethodPost, deskPath, `{"hook_event_name":"PermissionRequest"}`, nil, http.StatusBadRequest},
		"a huge body":   {http.MethodPost, deskPath, valid + strings.Repeat(" ", deskBodyLimit), nil, http.StatusBadRequest},
	}
	client := &http.Client{Transport: &http.Transport{}}
	for name, test := range tests {
		request, err := http.NewRequestWithContext(t.Context(), test.method, strings.TrimSuffix(opened.page.Address(), deskPath)+test.path, strings.NewReader(test.body))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Authorization", "Bearer "+opened.page.Token())
		if test.change != nil {
			test.change(request)
		}
		response, err := client.Do(request)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		_ = response.Body.Close()
		if response.StatusCode != test.status {
			t.Errorf("%s: status = %d, want %d", name, response.StatusCode, test.status)
		}
	}
	if asked != 1 {
		t.Fatalf("%d requests reached a person, want 1", asked)
	}
}

type notedReport struct {
	noted   []string
	live    []string
	steps   []step
	changes []nodelink.AgentChange
	stops   []string
	places  []nodelink.AgentAnswerPlace
	rounds  [][]nodelink.AgentLoop
}

func (n *notedReport) opens(kind, tool string) string {
	id := kind + strconv.Itoa(len(n.live))
	n.live = append(n.live, strings.TrimSpace("opens "+id+" "+tool))
	return id
}
func (n *notedReport) writes(block, text string) { n.live = append(n.live, block+" += "+text) }
func (n *notedReport) drops(block string)        { n.live = append(n.live, "drops "+block) }
func (n *notedReport) lands(block string, report func()) {
	before := len(n.noted)
	report()
	n.live = append(n.live, "lands "+block+" as "+strings.Join(n.noted[before:], ","))
}

func (n *notedReport) answered(place *nodelink.AgentAnswerPlace) {
	if place != nil {
		n.places = append(n.places, *place)
	}
}
func (n *notedReport) message(text string) { n.noted = append(n.noted, "message "+text) }
func (n *notedReport) tool(used step, arguments string) {
	n.noted = append(n.noted, "tool "+used.tool+" "+arguments)
	n.steps = append(n.steps, used)
}
func (n *notedReport) result(used step, done stepResult) {
	line := "result " + used.tool + " " + done.output
	if done.failed {
		line += " failed"
	}
	n.noted = append(n.noted, line)
	n.steps = append(n.steps, used)
	n.changes = append(n.changes, done.changes...)
}
func (n *notedReport) helper(id string, told nodelink.AgentHelper, text, reason string) {
	parts := []string{"helper", id, told.State}
	for name, value := range map[string]string{"description": told.Description, "kind": told.Kind, "task": told.Task, "answer": text, "reason": reason} {
		if value != "" {
			parts = append(parts, name+"="+value)
		}
	}
	slices.Sort(parts[3:])
	n.noted = append(n.noted, strings.Join(parts, " "))
}
func (n *notedReport) helperSays(id, text string) {
	n.noted = append(n.noted, "helper "+id+" says "+text)
}
func (n *notedReport) madeBy(string) {}
func (n *notedReport) meets(known []string, kind, prefix string) {
	if !slices.Contains(known, kind) {
		n.noted = append(n.noted, "unknown "+prefix+kind)
	}
}
func (n *notedReport) problem(text string)     { n.noted = append(n.noted, "problem "+text) }
func (n *notedReport) resumeWith(token string) { n.noted = append(n.noted, "resume "+token) }
func (n *notedReport) working()                { n.noted = append(n.noted, "working") }
func (n *notedReport) idle()                   { n.noted = append(n.noted, "idle") }
func (n *notedReport) fail(reason string)      { n.noted = append(n.noted, "fail "+reason) }
func (n *notedReport) failOverloaded(reason string) {
	n.noted = append(n.noted, "fail overloaded "+reason)
}
func (n *notedReport) overloaded(isNow bool) {
	n.noted = append(n.noted, fmt.Sprintf("overloaded %t", isNow))
}

func (n *notedReport) loops(told []nodelink.AgentLoop) { n.rounds = append(n.rounds, told) }
func (n *notedReport) beginsRound(time.Time)           { n.noted = append(n.noted, "round") }
func (n *notedReport) runsBehind(count int) {
	n.noted = append(n.noted, "behind "+strconv.Itoa(count))
}
func (n *notedReport) room(used, size int64) {
	n.noted = append(n.noted, fmt.Sprintf("room %d of %d", used, size))
}
func (n *notedReport) runs(model, effort string) {
	n.noted = append(n.noted, strings.TrimSpace("runs "+model+" "+effort))
}
func (n *notedReport) acts(policy, because string) {
	n.noted = append(n.noted, strings.TrimSpace("acts "+policy+" "+because))
}
func (n *notedReport) stoppedBy(agent, reason string) { n.stops = append(n.stops, agent+" "+reason) }
func (n *notedReport) tasks(told nodelink.AgentTasks) {
	n.noted = append(n.noted, fmt.Sprintf("tasks %v", told.Items))
}
func (n *notedReport) goal(now nodelink.AgentGoal) {
	n.noted = append(n.noted, "goal "+now.State+" "+now.Text)
}
func (n *notedReport) haltsGoal(string) bool { return false }
func (n *notedReport) tells(detail string)   { n.noted = append(n.noted, "tells "+detail) }
func (n *notedReport) titled(text string) {
	n.noted = append(n.noted, "titled "+text)
}

func (n *notedReport) suggested(text string) {
	n.noted = append(n.noted, "suggested "+text)
}
func (n *notedReport) holds(time.Time) { n.noted = append(n.noted, "holds") }
func (n *notedReport) rests(time.Time) { n.noted = append(n.noted, "rests") }

func wantNoted(t *testing.T, report *notedReport, want ...string) {
	t.Helper()
	if !slices.Equal(report.noted, want) {
		t.Fatalf("noted %q, want %q", report.noted, want)
	}
	report.noted = nil
}

func converseWithClaude(t *testing.T) (*notedReport, *claudeConversation, func() string) {
	t.Helper()
	report := &notedReport{}
	var written bytes.Buffer
	talk, matches := claude{}.converse(run{report: report, live: report, goOn: true}, func(message any) error { return json.NewEncoder(&written).Encode(message) }).(*claudeConversation)
	if !matches {
		t.Fatal("claude has another conversation")
	}
	return report, talk, func() string {
		var sent claudeInput
		if err := json.NewDecoder(&written).Decode(&sent); err != nil {
			t.Fatal(err)
		}
		return sent.UUID
	}
}

func TestClaudeOutputBecomesEvents(t *testing.T) {
	t.Parallel()
	report, talk, _ := converseWithClaude(t)
	for _, line := range []string{
		`not json`,
		`{"type":"system","subtype":"init","session_id":"abc"}`,
		`{"type":"system","subtype":"api_retry","message":"text instead of an object"}`,
		`{"type":"assistant","message":{"content":[{"type":"thinking","thinking":"hm"},{"type":"text","text":"Hello"},{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"ls"}}]}}`,
		`{"type":"assistant","parent_tool_use_id":"t1","message":{"content":[{"type":"text","text":"from a helper"},{"type":"tool_use","id":"t2","name":"Read","input":{"file_path":"a"}}]}}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t2","content":[{"type":"text","text":"one"},{"type":"image"}]}]}}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"no such file","is_error":true}]}}`,
		`{"type":"user","message":{"content":"plain text"}}`,
	} {
		talk.receive([]byte(line))
	}
	wantNoted(t, report, "resume abc", "working", "message Hello", "tool Bash command: ls", "helper t1 working", "helper t1 says from a helper",
		"tool Read file_path: a", "result Read one\n[image]", "helper t1 failed reason=no such file", "result Bash no such file failed")
}

func TestClaudeIsIdleOnlyWhenEveryMessageIsAnswered(t *testing.T) {
	t.Parallel()
	report, talk, sent := converseWithClaude(t)
	if err := talk.send(prompt{text: "one"}); err != nil {
		t.Fatal(err)
	}
	first := sent()
	if err := talk.send(prompt{text: "two"}); err != nil {
		t.Fatal(err)
	}
	second := sent()
	wantNoted(t, report, "working", "working")
	talk.receive([]byte(`{"type":"result","subtype":"success","result":"first answer","user_message_uuid":"` + first + `"}`))
	wantNoted(t, report, "message first answer")
	talk.receive([]byte(`{"type":"result","subtype":"success","result":"","origin":{"kind":"task-notification"}}`))
	wantNoted(t, report, "message ")
	talk.receive([]byte(`{"type":"result","subtype":"success","user_message_uuids":["` + first + `","` + second + `"]}`))
	wantNoted(t, report, "message ", "idle")

	if err := talk.send(prompt{text: "blocked by a hook"}); err != nil {
		t.Fatal(err)
	}
	talk.receive([]byte(`{"type":"system","subtype":"session_state_changed","state":"idle"}`))
	wantNoted(t, report, "working")
	talk.receive([]byte(`{"type":"result","subtype":"success","user_message_uuid":"other"}`))
	wantNoted(t, report, "message ", "idle")
	talk.receive([]byte(`{"type":"system","subtype":"session_state_changed","state":"running"}`))
	wantNoted(t, report, "working")
}

func TestClaudeFailuresKeepTheirReason(t *testing.T) {
	t.Parallel()
	for line, want := range map[string]string{
		`{"type":"result","subtype":"success","is_error":true,"result":"Invalid API key"}`: "fail Invalid API key",
		`{"type":"result","subtype":"error_during_execution","errors":["first","second"]}`: "fail first\nsecond",
		`{"type":"result","subtype":"error_max_turns","is_error":true}`:                    "fail claude ended the turn with error max turns",
	} {
		report, talk, _ := converseWithClaude(t)
		talk.receive([]byte(line))
		wantNoted(t, report, want)
	}
}

func TestClaudeDoesNotWaitForAMessageItNeverGot(t *testing.T) {
	t.Parallel()
	report := &notedReport{}
	full := false
	talk := claude{}.converse(run{report: report}, func(any) error {
		if full {
			return nodelink.Errorf(nodelink.CodeUnavailable, "the agent does not read its messages")
		}
		return nil
	})
	if err := talk.send(prompt{text: "one"}); err != nil {
		t.Fatal(err)
	}
	full = true
	if err := talk.send(prompt{text: "two"}); err == nil {
		t.Fatal("a lost message was accepted")
	}
	conversation, _ := talk.(*claudeConversation)
	if len(conversation.unanswered) != 1 {
		t.Fatalf("%d messages wait for an answer", len(conversation.unanswered))
	}
}

func TestOnlyALimitThatIsResetIsWaitedFor(t *testing.T) {
	t.Parallel()
	resets := strconv.FormatInt(time.Now().Add(time.Hour).Unix(), 10)
	rejected := `{"type":"rate_limit_event","rate_limit_info":{"status":"rejected","resetsAt":` + resets + `}}`
	failed := `{"type":"result","subtype":"success","is_error":true,"api_error_status":429,"result":"limit"}`
	for name, test := range map[string]struct {
		lines []string
		want  string
	}{
		"a session limit":       {[]string{rejected, failed}, "rests"},
		"no reset is named":     {[]string{failed}, "fail limit"},
		"credits are needed":    {[]string{strings.Replace(rejected, `"status"`, `"errorCode":"credits_required","status"`, 1), failed}, "fail limit"},
		"another error":         {[]string{rejected, strings.Replace(failed, "429", "500", 1)}, "fail limit"},
		"it was lifted since":   {[]string{rejected, strings.Replace(rejected, "rejected", "allowed", 1), failed}, "fail limit"},
		"the turn went on":      {[]string{rejected, `{"type":"result","subtype":"success","result":"fine","user_message_uuid":"x"}`, failed}, "message fine,idle,fail limit"},
		"a busy service":        {[]string{rejected, `{"type":"system","subtype":"api_retry","error":"overloaded"}`, failed}, "rests"},
		"a retry with no reset": {[]string{`{"type":"system","subtype":"api_retry","error":"rate_limit"}`, failed}, "fail limit"},
	} {
		report, talk, _ := converseWithClaude(t)
		for _, line := range test.lines {
			talk.receive([]byte(line))
		}
		if noted := strings.Join(report.noted, ","); noted != test.want {
			t.Errorf("%s: noted %q, want %q", name, noted, test.want)
		}
	}
}

func TestAStepThatNobodyDecidesDoesNotRun(t *testing.T) {
	t.Parallel()
	opened, err := openDesk(run{
		requests:   newClaudeRequests(time.Hour, func(context.Context, asking) nodelink.AgentDecision { return nodelink.AgentDecision{} }),
		decideStep: func(context.Context, asking) (nodelink.AgentDecision, bool) { return nodelink.AgentDecision{}, true },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer opened.close()
	content, err := json.Marshal(opened.hooks())
	if err != nil {
		t.Fatal(err)
	}
	var written map[string][]struct {
		Hooks []struct {
			OnFailure string `json:"onFailure"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(content, &written); err != nil {
		t.Fatal(err)
	}
	for event, want := range map[string]string{toolEvent: "block", permissionEvent: "block", stopEvent: "", promptEvent: ""} {
		if groups := written[event]; len(groups) != 1 || len(groups[0].Hooks) != 1 || groups[0].Hooks[0].OnFailure != want {
			t.Errorf("without an answer to %s Claude Code does %+v, want %q", event, groups, want)
		}
	}
}
