package agents

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var secretQuestions = []nodelink.AgentQuestion{
	{Title: "Store", Text: "Which secret store?", Choices: []nodelink.AgentChoice{{Label: "Postgres", Description: "A server"}, {Label: "SQLite"}}},
	{Text: "Which secret browsers?", Choices: []nodelink.AgentChoice{{Label: "Firefox"}, {Label: "Safari"}}, Multiple: true},
}

func (b *bench) working() string {
	b.t.Helper()
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking))
	return id
}

func (b *bench) request(sessionID, kind, summary string, questions ...nodelink.AgentQuestion) *pendingAsk {
	b.t.Helper()
	return b.askFor(nodelink.AgentApproval{
		ID: uuid.Must(uuid.NewV7()).String(), SessionID: sessionID, Run: 1, Tool: kind, Kind: kind, Summary: summary, Questions: questions, AnswerSeconds: b.patience,
	})
}

func (b *bench) reply(api humatest.TestAPI, approvalID, decision string, answers ...map[string]any) int {
	b.t.Helper()
	return api.Post("/agent-approvals/"+approvalID+"/decision", map[string]any{"decision": decision, "answers": append([]map[string]any{}, answers...)}).Code
}

func picked(choices ...int) map[string]any {
	return map[string]any{"choices": choices}
}

func inWords(text string) map[string]any {
	return map[string]any{"text": text}
}

func (b *bench) lastEvent(id string) AgentEvent {
	b.t.Helper()
	timeline := b.events(id)
	return timeline[len(timeline)-1]
}

func TestAQuestionIsAnsweredFromAnotherDevice(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.working()
	asked := b.request(id, kindQuestion, "Which secret store?", secretQuestions...)
	waiting := b.approval(asked.id)
	if waiting.Kind != kindQuestion || len(waiting.Questions) != 2 || waiting.Questions[0].Choices[0] != (AgentChoice{Label: "Postgres", Description: "A server"}) || !waiting.Questions[1].Multiple {
		t.Fatalf("the phone shows %+v", waiting)
	}
	until.True(b.t, "the question is pushed", func() bool { return len(b.fixture.Push.Sent()) == 1 })
	if body := b.fixture.Push.Sent()[0].Body; body != "workshop asks you something" {
		t.Fatalf("the push message says %q", body)
	}
	for name, answers := range map[string][]map[string]any{
		"none":                            nil,
		"too few":                         {picked(0)},
		"too many":                        {picked(0), picked(0), picked(0)},
		"nothing chosen":                  {picked(0), picked()},
		"an unknown choice":               {picked(2), picked(0)},
		"two for one":                     {picked(0, 1), picked(0)},
		"a choice and text":               {{"choices": []int{0}, "text": "both"}, picked(0)},
		"twice the same":                  {picked(0), picked(1, 1)},
		"a blank text":                    {inWords("  "), picked(0)},
		"a picture for an older computer": {{"choices": []int{0}, "attachments": []string{"01940000-0000-7000-8000-000000000001"}}, picked(0)},
	} {
		if code := b.reply(b.phone, asked.id, "allow", answers...); code != http.StatusUnprocessableEntity {
			t.Errorf("%s: status = %d", name, code)
		}
	}
	coretest.WantStatus(t, b.reply(b.phone, asked.id, "deny", picked(0), picked(0)), http.StatusUnprocessableEntity)
	b.wantState(id, stateWaiting)

	given := []map[string]any{inWords(" my own "), {"choices": []int{1, 0}, "text": "and Chrome"}}
	coretest.WantStatus(t, b.reply(b.phone, asked.id, "allow", given...), http.StatusOK)
	coretest.WantStatus(t, b.reply(b.laptop, asked.id, "allow", given...), http.StatusOK)
	coretest.WantStatus(t, b.reply(b.laptop, asked.id, "allow", picked(0), picked(0)), http.StatusConflict)
	decision := asked.wait(t)
	if !decision.Allowed || len(decision.Answers) != 2 || decision.Answers[0].Text != "my own" || !slices.Equal(decision.Answers[1].Choices, []int64{0, 1}) || decision.Answers[1].Text != "and Chrome" {
		t.Fatalf("the agent received %+v", decision)
	}
	if answered := b.approval(asked.id); len(answered.Answers) != 2 || answered.Answers[0].Text != "my own" {
		t.Fatalf("the answered question is %+v", answered)
	}
	last := b.lastEvent(id)
	if last.Asked == nil || last.Asked.Kind != kindQuestion || last.Asked.Outcome != statusAllowed || len(last.Asked.Questions) != 2 || last.Asked.Answers[0].Text != "my own" || last.Detail != "answered from phone" {
		t.Fatalf("the timeline ends with %+v", last)
	}
	entries := b.fixture.Audit.Entries()
	if !slices.Contains(entries, coretest.AuditEntry{Action: answerAction, Target: asked.id, Outcome: core.Succeeded}) {
		t.Fatalf("the audit log has %+v", entries)
	}
}

func TestAQuestionCanEndWithoutAnAnswer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.working()
	refused := b.request(id, kindQuestion, "Which?", secretQuestions...)
	coretest.WantStatus(t, b.decide(b.phone, refused.id, "deny", "take any"), http.StatusOK)
	if decision := refused.wait(t); decision.Allowed || decision.Reason != "take any" {
		t.Fatalf("the agent received %+v", decision)
	}
	if last := b.lastEvent(id); last.Asked == nil || last.Asked.Outcome != statusDenied || last.Asked.Reason != "take any" || last.Detail != "left without an answer from phone: take any" {
		t.Fatalf("the timeline ends with %+v", last)
	}

	withdrawn := b.request(id, kindQuestion, "Which?", secretQuestions...)
	b.deliver(id, nodelink.AgentEvent{Number: 2, Run: 1, Kind: "state", ApprovalID: withdrawn.id})
	if last := b.lastEvent(id); last.Asked == nil || last.Asked.Outcome != withdrawnOutcome || last.Asked.Reason != "" {
		t.Fatalf("the timeline ends with %+v", last)
	}

	expired := b.request(id, kindQuestion, "Which?", secretQuestions...)
	b.clock.advance(defaultAnswerWindow + time.Second)
	if err := b.service.expireOverdue(t.Context()); err != nil {
		t.Fatal(err)
	}
	if decision := expired.wait(t); !decision.Expired {
		t.Fatalf("the agent received %+v", decision)
	}
	if last := b.lastEvent(id); last.Asked == nil || last.Asked.Outcome != statusExpired || last.Detail != unansweredReason {
		t.Fatalf("the timeline ends with %+v", last)
	}
	coretest.WantStatus(t, b.reply(b.phone, expired.id, "allow", picked(0), picked(0)), http.StatusConflict)
}

func TestAPermissionHasNoAnswers(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.working()
	asked := b.ask(id)
	if shown := b.approval(asked.id); shown.Kind != kindPermission || shown.Questions != nil {
		t.Fatalf("the phone shows %+v", shown)
	}
	coretest.WantStatus(t, b.reply(b.phone, asked.id, "allow", picked(0)), http.StatusUnprocessableEntity)
	coretest.WantStatus(t, b.decide(b.phone, asked.id, "allow", ""), http.StatusOK)
	asked.wait(t)
	if last := b.lastEvent(id); last.Asked != nil {
		t.Fatalf("the timeline ends with %+v", last)
	}
}

func TestABrokenQuestionIsRefused(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.working()
	many := slices.Repeat([]nodelink.AgentQuestion{{Text: "Which?"}}, questionsAtMost+1)
	crowded := []nodelink.AgentQuestion{{Text: "Which?", Choices: slices.Repeat([]nodelink.AgentChoice{{Label: "This"}}, choicesAtMost+1)}}
	for name, asked := range map[string]nodelink.AgentApproval{
		"no question":  {Kind: kindQuestion},
		"a blank one":  {Kind: kindQuestion, Questions: []nodelink.AgentQuestion{{Text: " "}}},
		"too many":     {Kind: kindQuestion, Questions: many},
		"many choices": {Kind: kindQuestion, Questions: crowded},
		"another kind": {Kind: "riddle"},
	} {
		asked.ID, asked.SessionID, asked.Run, asked.Tool, asked.Summary = uuid.NewString(), id, 1, "question", "Which?"
		if err := b.link(t.Context(), workshop, nodelink.MethodAgentApproval, asked, nil); !refusedWith(err, nodelink.CodeInvalid) {
			t.Errorf("%s: the hub said %v", name, err)
		}
	}
	b.wantState(id, stateWorking)
}

func (b *bench) startWithAPlan(changes map[string]any, headers ...any) (AgentSession, int) {
	b.t.Helper()
	body := map[string]any{"prompt": "fix the private bug", "targets": []any{target(workshop)}, "planFirst": true}
	for name, value := range changes {
		body[name] = value
	}
	response := b.laptop.Post("/agent-sessions", append(headers, body)...)
	if response.Code != http.StatusCreated {
		return AgentSession{}, response.Code
	}
	return coretest.Decode[AgentSessionList](b.t, response.Body.Bytes()).Items[0], response.Code
}

func TestASessionPlansUntilItsPlanIsApproved(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session, _ := b.startWithAPlan(nil, keyed("start-with-a-plan"))
	if last := b.node.started[len(b.node.started)-1]; !last.Plans || !last.Asks || !session.Planning {
		t.Fatalf("the computer was told %+v and the phone %+v", last, session)
	}
	b.deliver(session.ID, state(1, 1, stateWorking))
	first := b.request(session.ID, kindPlan, "# A secret plan")
	until.True(b.t, "the plan is pushed", func() bool { return len(b.fixture.Push.Sent()) == 1 })
	if body := b.fixture.Push.Sent()[0].Body; body != "workshop has a plan for you to read" {
		t.Fatalf("the push message says %q", body)
	}
	coretest.WantStatus(t, b.decide(b.phone, first.id, "deny", "smaller steps"), http.StatusOK)
	if decision := first.wait(t); decision.Allowed || decision.Reason != "smaller steps" || !b.session(session.ID).Planning {
		t.Fatalf("the agent received %+v", decision)
	}
	if last := b.lastEvent(session.ID); last.Asked == nil || last.Asked.Kind != kindPlan || last.Asked.Reason != "smaller steps" || !strings.HasPrefix(last.Detail, "a change of the plan was asked for from phone") {
		t.Fatalf("the timeline ends with %+v", last)
	}

	second := b.request(session.ID, kindPlan, "# A smaller plan")
	coretest.WantStatus(t, b.decide(b.phone, second.id, "allow", ""), http.StatusOK)
	if !second.wait(t).Allowed || b.session(session.ID).Planning {
		t.Fatal("the session still plans")
	}
	again, _ := b.startWithAPlan(nil, keyed("start-with-a-plan"))
	if again.ID != session.ID || len(b.node.started) != 1 {
		t.Fatalf("the repeated start answered with %+v", again)
	}
	if _, code := b.startWithAPlan(map[string]any{"planFirst": false}, keyed("start-with-a-plan")); code != http.StatusConflict {
		t.Fatalf("another start with the same key: status = %d", code)
	}

	b.deliver(session.ID, state(2, 1, stateFailed))
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+session.ID+"/messages", map[string]any{"text": "go on"}).Code, http.StatusAccepted)
	if last := b.node.started[len(b.node.started)-1]; len(b.node.started) != 2 || last.Plans || !last.Asks {
		t.Fatalf("the agent goes on with %+v", last)
	}
}

func TestAnUnapprovedPlanSurvivesARestartOfTheAgent(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	session, _ := b.startWithAPlan(nil)
	b.deliver(session.ID, state(1, 1, stateWorking), state(2, 1, stateFailed))
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+session.ID+"/messages", map[string]any{"text": "go on"}).Code, http.StatusAccepted)
	if last := b.node.started[len(b.node.started)-1]; len(b.node.started) != 2 || !last.Plans {
		t.Fatalf("the agent goes on with %+v", last)
	}
}

func TestAPlanNeedsAComputerThatCanAndSomethingToChange(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	if _, code := b.startWithAPlan(map[string]any{"approvalPolicy": readOnlyPolicy}); code != http.StatusUnprocessableEntity {
		t.Fatalf("a plan without a change: status = %d", code)
	}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentStartPlanned] = func(string, any) (any, error) {
		return nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "not known here")
	}
	session, _ := b.startWithAPlan(nil)
	if session.State != stateFailed || session.Failure != errCannotPlan.Error() || len(b.node.started) != 0 {
		t.Fatalf("an older computer started %+v", session)
	}
}
