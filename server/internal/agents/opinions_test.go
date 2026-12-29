package agents

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const opinionPush = "Codex gave a second opinion"

func (b *bench) judges(shares map[string]float64) {
	b.t.Helper()
	b.offers(nodelink.AgentProvider{Name: "claude"}, nodelink.AgentProvider{Name: "codex"})
	b.used(shares)
}

func (b *bench) judge(id, provider string, about map[string]any, headers ...any) *httptest.ResponseRecorder {
	wanted := map[string]any{"provider": provider}
	maps.Copy(wanted, about)
	return b.phone.Post("/agent-sessions/"+id+"/opinions", append([]any{wanted}, headers...)...)
}

func (b *bench) judging(id, provider string, about map[string]any, headers ...any) AgentOpinion {
	b.t.Helper()
	response := b.judge(id, provider, about, headers...)
	coretest.WantStatus(b.t, response.Code, http.StatusCreated)
	return coretest.Decode[AgentOpinion](b.t, response.Body.Bytes())
}

func (b *bench) opinions(id string) []AgentOpinion {
	b.t.Helper()
	response := b.phone.Get("/agent-sessions/" + id + "/opinions")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentOpinionList](b.t, response.Body.Bytes()).Items
}

func (b *bench) whoJudges(id, query string) AgentOpinionChoices {
	b.t.Helper()
	response := b.phone.Get("/agent-sessions/" + id + "/opinion-choices?" + query)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentOpinionChoices](b.t, response.Body.Bytes())
}

func (b *bench) answersOnce() (id string, sequence int64) {
	b.t.Helper()
	id = b.work()
	b.compared(id)
	b.deliver(id, said(4, "the parser is done"), state(5, 1, stateIdle),
		nodelink.AgentEvent{Number: 6, Run: 1, Kind: kindPrompt, Text: "a later wish"}, state(7, 1, stateWorking))
	for _, event := range b.events(id) {
		if event.Text == "the parser is done" {
			sequence = event.Sequence
		}
	}
	return id, sequence
}

func (b *bench) opines(id string, how ...nodelink.AgentEvent) {
	b.t.Helper()
	b.deliver(id, append([]nodelink.AgentEvent{{Number: 1, Run: 1, Kind: kindPrompt, Text: b.starts()[len(b.starts())-1].Prompt}, state(2, 1, stateWorking)}, how...)...)
}

func (b *bench) restOpinions() {
	b.t.Helper()
	if err := b.service.restOpinions(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
}

func TestAnotherAgentLooksAtAnAnswer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.judges(nil)
	b.answerWith(nodelink.MethodAgentChanges, nodelink.AgentChanges{Files: []nodelink.AgentChangedFile{{Path: "parser.go"}, {Path: "logo.png", Hidden: nodelink.HiddenBinary}}}, nil)
	b.answerWith(nodelink.MethodAgentDiff, nodelink.AgentChange{Path: "parser.go", Diff: "+func parse()"}, nil)
	judged, answer := b.answersOnce()
	before, project := outline(b.events(judged)), b.session(judged).ProjectID

	choices := b.whoJudges(judged, "sequence="+strconv.FormatInt(answer, 10))
	if len(choices.Items) != 2 || choices.Items[0].Provider != "codex" || choices.Items[0].Same || !choices.Items[1].Same || choices.Items[0].Obstacle != "" || choices.TextTokens < 100 {
		t.Fatalf("the choices are %+v", choices)
	}
	about := map[string]any{"sequence": answer}
	made := b.judging(judged, "codex", about, "Idempotency-Key: one-opinion")
	start := b.wantStarts(2)
	if start.Provider != "codex" || start.ApprovalPolicy != readOnlyPolicy || start.Asks || start.GoOn || start.Directory != "/work/app" || start.Model != "" {
		t.Errorf("the opinion starts with %+v", start)
	}
	place := 0
	for _, part := range []string{opinionOpening + ", Claude Code.", "fix the private bug", "# The answer to look at\n\nthe parser is done", "- parser.go\n- logo.png", "## parser.go\n\n+func parse()", "Say in the first sentence whether you agree."} {
		found := strings.Index(start.Prompt[place:], part)
		if found < 0 {
			t.Fatalf("%q is missing or in the wrong place of\n%s", part, start.Prompt)
		}
		place += found
	}
	if strings.Contains(start.Prompt, "a later wish") {
		t.Error("the opinion hears what was said after the answer")
	}
	if again := b.judging(judged, "codex", about, "Idempotency-Key: one-opinion"); again.SessionID != made.SessionID {
		t.Error("the same request asked twice")
	}
	coretest.WantStatus(t, b.judge(judged, "claude", about).Code, http.StatusConflict)

	b.opines(made.SessionID, said(3, "Let me look."))
	if told := b.opinions(judged); len(told) != 1 || told[0].State != opinionWorking || told[0].Text != "" || told[0].Sequence != answer {
		t.Fatalf("while it works the opinions are %+v", told)
	}
	if listed := b.listed(""); !slices.Equal(listed, []string{judged}) {
		t.Errorf("the list has %q", listed)
	}
	b.wantManager(project, judged)
	if shown := b.project(project); shown.Others.Total != 0 || shown.Computers[0].Agents != 1 {
		t.Errorf("the project has %+v and %+v", shown.Others, shown.Computers)
	}
	b.deliver(made.SessionID, said(4, "I do not agree: parse() ignores errors."), state(5, 1, stateIdle))
	b.restOpinions()
	b.restOpinions()
	b.wantState(made.SessionID, stateStopped)
	if stops := b.node.stops(); len(stops) != 1 || stops[0].SessionID != made.SessionID {
		t.Errorf("the computer stopped %+v", stops)
	}
	if counted := b.session(judged).Opinions; counted != 1 {
		t.Errorf("the session has %d opinions", counted)
	}
	if told := b.opinions(judged)[0]; told.State != opinionDone || told.Text != "I do not agree: parse() ignores errors." {
		t.Errorf("the opinion is %+v", told)
	}
	pushes := b.fixture.Push.Sent()
	if last := pushes[len(pushes)-1]; last.Body.String() != opinionPush || last.Data["sessionId"] != judged || strings.Count(strings.Join(b.pushed(), "\n"), opinionPush) != 1 {
		t.Errorf("the pushes are %q, the last one leads to %v", b.pushed(), last.Data)
	}
	opinion := b.session(made.SessionID)
	if asked := b.events(made.SessionID)[0]; asked.Text != "Give a second opinion on this answer of Claude Code." || asked.Detail != opinionPrompt || opinion.OpinionOf == nil || opinion.OpinionOf.SessionID != judged {
		t.Errorf("the session of the opinion is %+v and begins with %+v", opinion, asked)
	}
	if after := outline(b.events(judged)); !slices.Equal(after, before) {
		t.Errorf("the session changed to %q", after)
	}
	coretest.WantStatus(t, b.judge(made.SessionID, "claude", map[string]any{"sequence": 3}).Code, http.StatusConflict)
}

func TestAnotherAgentReviewsTheChanges(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.judges(nil)
	changes := map[string]any{"changes": true}
	b.answerWith(nodelink.MethodAgentChanges, nodelink.AgentChanges{}, nil)
	judged, answer := b.answersOnce()
	coretest.WantStatus(t, b.judge(judged, "codex", changes).Code, http.StatusConflict)
	coretest.WantStatus(t, b.judge(judged, "codex", map[string]any{"changes": true, "sequence": answer}).Code, http.StatusUnprocessableEntity)

	b.answerWith(nodelink.MethodAgentChanges, nodelink.AgentChanges{Files: []nodelink.AgentChangedFile{{Path: "parser.go"}}}, nil)
	b.answerWith(nodelink.MethodAgentDiff, nodelink.AgentChange{Path: "parser.go", Diff: "+func parse()"}, nil)
	if choices := b.whoJudges(judged, "changes=true"); len(choices.Items) != 2 || choices.TextTokens < 100 {
		t.Fatalf("the choices are %+v", choices)
	}
	made := b.judging(judged, "codex", changes, "Idempotency-Key: one-review")
	b.deliver(judged, said(8, "a later answer"))
	if again := b.judging(judged, "codex", changes, "Idempotency-Key: one-review"); again.SessionID != made.SessionID {
		t.Error("the same request reviewed twice")
	}
	start := b.wantStarts(2)
	if start.ApprovalPolicy != readOnlyPolicy || strings.Contains(start.Prompt, "to look at\n\n") {
		t.Errorf("the review starts with %+v", start)
	}
	for _, part := range []string{"fix the private bug", "a later wish", "- parser.go", "+func parse()", "whether the changes can stay as they are"} {
		if !strings.Contains(start.Prompt, part) {
			t.Errorf("%q is missing in\n%s", part, start.Prompt)
		}
	}
	if made.Sequence != answer {
		t.Errorf("the review stands at %d, want the answer at %d", made.Sequence, answer)
	}
	b.opines(made.SessionID, said(3, "They cannot stay."), state(4, 1, stateIdle))
	b.restOpinions()
	if told := b.opinions(judged); len(told) != 1 || !told[0].Changes || told[0].Sequence != answer || told[0].Text != "They cannot stay." {
		t.Errorf("the reviews are %+v", told)
	}
	if _, err := b.service.database.Exec(t.Context(), "UPDATE agent_sessions SET rewound = int8multirange(int8range($2, NULL)) WHERE id = $1", judged, answer); err != nil {
		t.Fatal(err)
	}
	if next := b.judging(judged, "claude", changes); next.Sequence >= answer {
		t.Errorf("after going back a review stands at %d, where nobody sees it", next.Sequence)
	}
	if pushed := strings.Join(b.pushed(), "\n"); !strings.Contains(pushed, "Codex reviewed the changes") {
		t.Errorf("the pushes are %q", pushed)
	}
	if asked := b.events(made.SessionID)[0]; asked.Text != "Review the changes of Claude Code." {
		t.Errorf("the review begins with %+v", asked)
	}
}

func TestAnAgentWithoutRoomGivesNoOpinion(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.judges(map[string]float64{"n7 codex": 93, "n7 claude": 40})
	judged, answer := b.answersOnce()
	about := map[string]any{"sequence": answer}
	items := b.whoJudges(judged, "sequence="+strconv.FormatInt(answer, 10)).Items
	if items[0].Provider != "claude" || !items[0].Same || items[0].Obstacle != "" || *items[0].Left != 60 || items[1].Obstacle != "less than 10 % of its limit is left" || items[1].ResetsAt == nil {
		t.Fatalf("the choices are %+v and %+v", items[0], items[1])
	}
	response := b.judge(judged, "codex", about)
	if response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), "Codex cannot be asked now: less than 10 % of its limit is left") {
		t.Errorf("the hub says %d %s", response.Code, response.Body)
	}
	coretest.WantStatus(t, b.judge(judged, "another", about).Code, http.StatusConflict)
	coretest.WantStatus(t, b.judge(judged, "claude", map[string]any{"sequence": 1}).Code, http.StatusNotFound)
	coretest.WantStatus(t, b.judge(judged, "claude", nil).Code, http.StatusUnprocessableEntity)
	b.wantStarts(1)
	b.judging(judged, "claude", about)
}

func TestAnOpinionOnAPlanThatWaits(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.judges(nil)
	judged := b.work()
	b.compared(judged)
	asked := b.request(judged, nodelink.AgentAsksPlan, "1. Write the parser")
	about := map[string]any{"approvalId": asked.id}
	made := b.judging(judged, "codex", about)
	if prompt := b.wantStarts(2).Prompt; !strings.Contains(prompt, "# The plan to look at\n\n1. Write the parser") {
		t.Errorf("the opinion hears\n%s", prompt)
	}
	if made.ApprovalID != asked.id || made.Sequence != 0 {
		t.Errorf("the opinion is about %+v", made.AgentOpinionSubject)
	}
	b.opines(made.SessionID, nodelink.AgentEvent{Number: 3, Run: 1, Kind: kindError, Text: "the usage limit is reached"}, state(4, 1, stateIdle))
	if told := b.opinions(judged)[0]; told.State != stateFailed || told.Failure != "the usage limit is reached" {
		t.Errorf("the opinion is %+v", told)
	}
	if b.approval(asked.id).Status != statusPending {
		t.Error("the plan no longer waits")
	}
	coretest.WantStatus(t, b.decide(b.phone, asked.id, "allow", ""), http.StatusOK)
	coretest.WantStatus(t, b.judge(judged, "codex", about).Code, http.StatusConflict)
}

func TestAnOpinionGoesWithItsSession(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.judges(nil)
	judged, answer := b.answersOnce()
	made := b.judging(judged, "codex", map[string]any{"sequence": answer})
	b.opines(made.SessionID)
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+judged).Code, http.StatusConflict)
	b.wantState(made.SessionID, stateWorking)
	b.deliver(judged, state(8, 1, stateIdle))
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+judged).Code, http.StatusNoContent)
	coretest.WantStatus(t, b.phone.Get("/agent-sessions/"+made.SessionID).Code, http.StatusNotFound)
	if !slices.ContainsFunc(b.node.stops(), func(stopped nodelink.AgentStop) bool { return stopped.SessionID == made.SessionID }) {
		t.Error("the agent of the opinion still runs")
	}
}

func TestAnOpinionDoesNotGoOnByItself(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.judges(nil)
	judged, answer := b.answersOnce()
	made := b.judging(judged, "codex", map[string]any{"sequence": answer})
	b.opines(made.SessionID)
	b.sync("second")
	b.goOn()
	b.wantState(made.SessionID, stateFailed)
	if again := b.wantStarts(3); again.SessionID != judged {
		t.Errorf("the computer started %+v", again)
	}
	if told := b.opinions(judged)[0]; told.State != stateFailed || told.Failure == "" {
		t.Errorf("the opinion is %+v", told)
	}
}
