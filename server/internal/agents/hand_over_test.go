package agents

import (
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const handedOverPush = "Handed over on workshop, because the usage limit is reached. Codex continues the task"

func (b *bench) offers(providers ...nodelink.AgentProvider) {
	b.fixture.Nodes.Handlers[nodelink.MethodAgentList] = func(string, any) (any, error) {
		return nodelink.AgentProviders{Providers: providers, Roots: []string{"/work"}}, nil
	}
}

func (b *bench) handsOver(provider string, changes map[string]any) AgentHandOverRule {
	b.t.Helper()
	wanted := map[string]any{"target": usualTargets[provider], "enabled": true}
	maps.Copy(wanted, changes)
	response := b.phone.Put("/agent-hand-overs/"+provider, wanted)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentHandOverRule](b.t, response.Body.Bytes())
}

func (b *bench) handOver() {
	b.t.Helper()
	if err := b.service.handOver(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) atLimit() string {
	b.t.Helper()
	b.offers(nodelink.AgentProvider{Name: "claude"}, nodelink.AgentProvider{Name: "codex", Plans: true})
	id := b.work()
	b.compared(id)
	b.deliver(id, said(4, "the parser is done, the tests are next"), limited(5, stateIdle, b.reset()))
	return id
}

func (b *bench) handedOver() (first, second string) {
	b.t.Helper()
	b.handsOver("claude", nil)
	first = b.atLimit()
	b.handOver()
	told := b.session(first).HandOver
	if told == nil || told.ToID == "" || told.ToProvider != "codex" || !told.Waits {
		b.t.Fatalf("the session says %+v", told)
	}
	return first, told.ToID
}

func (b *bench) turnEnds(id string, how nodelink.AgentEvent) {
	b.t.Helper()
	how.Number = 2
	b.deliver(id, state(1, 1, stateWorking), how)
}

func (b *bench) afterReset() {
	b.t.Helper()
	b.clock.advance(3*time.Hour + spreadOver)
	b.goOn()
}

func (b *bench) lastDetail(id string) string {
	b.t.Helper()
	events := b.events(id)
	return events[len(events)-1].Detail
}

func TestAnAgentAtItsLimitHandsItsTaskOver(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.offers(nodelink.AgentProvider{Name: "claude"}, nodelink.AgentProvider{Name: "codex"})
	b.answerWith(nodelink.MethodAgentChanges, nodelink.AgentChanges{Files: []nodelink.AgentChangedFile{{Path: "parser.go"}, {Path: "parser_test.go"}}, Unlisted: 3}, nil)
	b.handsOver("claude", map[string]any{"model": "gpt-5", "effort": "high", "approvalPolicy": "edit"})
	first := b.work()
	b.compared(first)
	doing := state(4, 1, stateWorking)
	doing.Tasks = &nodelink.AgentTasks{Whole: true, Items: []nodelink.AgentTask{{ID: "1", Text: "write the parser", State: nodelink.TaskDone}, {ID: "2", Text: "write its tests", State: nodelink.TaskWorking}}}
	doing.Goal = &nodelink.AgentGoal{Text: "every test passes", State: nodelink.GoalLimited}
	resets := b.reset()
	b.deliver(first, doing, said(5, "the parser is done"), nodelink.AgentEvent{Number: 6, Run: 1, Kind: "prompt", Text: "use tabs"}, limited(7, stateWorking, resets))
	b.handOver()
	b.handOver()
	if stops := b.node.stops(); len(stops) != 1 || stops[0].SessionID != first || stops[0].Run != 2 {
		t.Fatalf("the computer stopped %+v", stops)
	}
	started := b.wantStarts(2)
	second := started.SessionID
	if started.Provider != "codex" || started.Directory != "/work/app" || started.Model != "gpt-5" || started.Effort != "high" || started.ApprovalPolicy != "ask" || started.ResumeToken != "" {
		t.Fatalf("the next agent started with %+v", started)
	}
	place := 0
	for _, part := range []string{handOverOpening + ", Claude Code.", "fix the private bug", "use tabs", "the parser is done", "# The goal that the owner set\n\nevery test passes", "- [x] write the parser\n- [~] write its tests", "- parser.go\n- parser_test.go\n- and 3 more"} {
		found := strings.Index(started.Prompt[place:], part)
		if found < 0 {
			t.Fatalf("%q is missing or in the wrong place of\n%s", part, started.Prompt)
		}
		place += found
	}
	b.wantWait(first, stateIdle, resets)
	b.wantPushed(handedOverPush)
	if detail := b.lastDetail(first); detail != "handed over to Codex" {
		t.Fatalf("the last line is %q", detail)
	}
	b.deliver(second, nodelink.AgentEvent{Number: 1, Run: 1, Kind: "prompt", Text: started.Prompt}, state(2, 1, stateWorking))
	next := b.session(second)
	if next.BegunBy != begunByHandOver || next.Title != "codex in app" || *next.HandOver != (AgentHandOver{FromID: first, FromProvider: "claude"}) {
		t.Fatalf("the next session is %+v with %+v", next, next.HandOver)
	}
	if said := b.events(second)[0]; said.Text != shortHandOver("claude") || said.Detail != handOverPrompt || said.Text != next.Prompt {
		t.Fatalf("the stored prompt is %+v", said)
	}
}

func TestTheFirstAgentWaitsForTheSecond(t *testing.T) {
	t.Parallel()
	for name, ending := range map[string]struct {
		event nodelink.AgentEvent
		held  string
		line  string
	}{
		"finished":   {event: state(0, 1, stateIdle), line: "Codex finished its turn, so this session does not continue by itself"},
		"stopped":    {event: state(0, 1, stateStopped), held: heldStopped, line: "Codex was stopped, so this session does not continue by itself"},
		"unanswered": {event: nodelink.AgentEvent{Run: 1, Kind: "state", State: stateIdle, Tool: "Bash"}, held: heldUnanswered, line: "nobody answered Codex, so this session does not continue by itself"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			first, second := b.handedOver()
			b.deliver(second, state(1, 1, stateWorking))
			b.afterReset()
			b.goOn()
			b.wantStarts(2)
			if waits := b.session(first); waits.Continues != continuesLimit || !waits.HandOver.Waits {
				t.Fatalf("the first session is %+v while the second one works", waits)
			}
			ending.event.Number = 2
			b.deliver(second, ending.event)
			b.goOn()
			b.goOn()
			b.wantStarts(2)
			if len(b.sends()) > 0 {
				t.Fatal("the first agent went on")
			}
			rests := b.wantState(first, stateIdle)
			if detail := b.lastDetail(first); rests.Continues != "" || rests.HandOver.Waits || detail != ending.line {
				t.Fatalf("the first session is %+v and says %q", rests, detail)
			}
		})
	}
}

func TestAFinishedTaskSettlesBeforeTheReset(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.handsOver("claude", nil)
	b.planner()
	b.offers(nodelink.AgentProvider{Name: "claude"}, nodelink.AgentProvider{Name: "codex"})
	wanted := scheduledFor("")
	first := b.wantProgress(wanted, core.PromptWorks, "").SessionID
	b.prompted(first, "", 1)
	b.deliver(first, limited(3, stateIdle, b.reset()))
	b.handOver()
	b.wantProgress(wanted, core.PromptWorks, "")
	b.turnEnds(b.session(first).HandOver.ToID, state(0, 1, stateIdle))
	b.goOn()
	b.wantProgress(wanted, core.PromptFinished, "")
}

func TestTheFirstAgentGoesOnWhenTheSecondOneCannot(t *testing.T) {
	t.Parallel()
	for name, ending := range map[string]nodelink.AgentEvent{
		"failed":            state(0, 1, stateFailed),
		"reached its limit": {Run: 1, Kind: "state", State: stateIdle, Detail: limitNote},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			first, second := b.handedOver()
			if ending.State == stateIdle {
				later := b.clock.read().Add(20 * time.Hour)
				ending.WaitsUntil = &later
			}
			b.turnEnds(second, ending)
			b.handOver()
			b.goOn()
			if len(b.sends()) > 0 {
				t.Fatal("the first agent went on before its reset")
			}
			b.afterReset()
			b.goOn()
			if sent := b.sends(); len(sent) != 1 || sent[0].SessionID != first || sent[0].Text != sharedPrompt {
				t.Fatalf("the first agent was asked with %+v", sent)
			}
			b.deliver(first, state(6, 2, stateWorking))
			b.clock.advance(20 * time.Hour)
			b.goOn()
			if len(b.sends()) != 1 {
				t.Fatal("both agents work at the same time")
			}
		})
	}
}

func TestADeletedAgentLeavesNoLink(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	first, second := b.handedOver()
	b.turnEnds(second, state(0, 1, stateIdle))
	b.goOn()
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+first).Code, http.StatusNoContent)
	if told := b.session(second); told.HandOver != nil {
		t.Fatalf("the session still leads to %+v", told.HandOver)
	}
}

func TestATaskIsHandedOverThreeTimesADay(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.handsOver("codex", nil)
	id := b.atLimit()
	b.handsOver("claude", nil)
	for count := range handOversADay {
		b.handOver()
		next := b.wantStarts(count + 2).SessionID
		b.clock.advance(4 * time.Hour)
		b.turnEnds(next, limited(0, stateIdle, b.reset()))
		id = next
	}
	b.handOver()
	b.wantStarts(handOversADay + 1)
	if told := b.session(id); told.HandOver.ToID != "" || told.Continues != continuesLimit {
		t.Fatalf("the last session is %+v with %+v", told, told.HandOver)
	}
	b.clock.advance(3*time.Hour + spreadOver)
	b.goOn()
	b.goOn()
	if sent := b.sends(); len(sent) != 1 || sent[0].SessionID != id || sent[0].Text != limitPrompt {
		t.Fatalf("after its reset only the last agent goes on, got %+v", sent)
	}
}

func TestATaskIsHandedOverOnlyWhenItMayBe(t *testing.T) {
	t.Parallel()
	resets := time.Now().Add(time.Hour)
	for name, prepare := range map[string]func(b *bench, id string){
		"nobody chose it":        func(b *bench, _ string) { b.handsOver("claude", map[string]any{"enabled": false}) },
		"the session keeps it":   func(b *bench, id string) { b.organize(id, map[string]any{"handOver": "off"}) },
		"nobody logged in":       func(b *bench, _ string) { b.offers(nodelink.AgentProvider{Name: "codex", Problem: "not logged in"}) },
		"the other is not there": func(b *bench, _ string) { b.offers(nodelink.AgentProvider{Name: "claude"}) },
		"the other is used up": func(b *bench, _ string) {
			b.offers(nodelink.AgentProvider{Name: "codex", Limits: []nodelink.AgentLimit{{Used: 100, ResetsAt: &resets}}})
		},
		"the reset comes soon":     func(b *bench, _ string) { b.clock.advance(3*time.Hour - 5*time.Minute) },
		"the computer is away":     func(b *bench, _ string) { b.linksWith() },
		"agents do not go on":      func(b *bench, _ string) { b.fixture.Settings.Values.AgentsGoOn = false },
		"another agent works here": func(b *bench, _ string) { b.deliver(b.startOne().ID, state(1, 1, stateWorking)) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.handsOver("claude", nil)
			id := b.atLimit()
			prepare(b, id)
			before := len(b.starts())
			b.handOver()
			b.wantStarts(before)
			if waits := b.session(id); waits.Continues != continuesLimit || waits.HandOver != nil && waits.HandOver.ToID != "" {
				t.Fatalf("the session is %+v", waits)
			}
			if slices.Contains(b.pushed(), handedOverPush) || len(b.node.stops()) > 0 {
				t.Fatal("the session was handed over")
			}
		})
	}
}

func TestALimitIsPushedWhenNobodyCanTakeOver(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.handsOver("claude", nil)
	id := b.atLimit()
	b.offers(nodelink.AgentProvider{Name: "claude"})
	b.wantPushed()
	b.handOver()
	b.handOver()
	b.wantPushed(waitsFor3Hours)
	b.offers(nodelink.AgentProvider{Name: "codex"})
	b.handOver()
	b.wantPushed(waitsFor3Hours, handedOverPush)
	b.wantWait(id, stateIdle, b.reset())
}

func TestOneSessionCanHandOverByItself(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.atLimit()
	b.handOver()
	b.wantStarts(1)
	if chosen := b.organize(id, map[string]any{"handOver": "on"}); chosen.HandOver == nil || chosen.HandOver.Choice != "on" {
		t.Fatalf("the session says %+v", chosen.HandOver)
	}
	b.handOver()
	b.wantStarts(2)
	if plain := b.organize(id, map[string]any{"handOver": "default"}); plain.HandOver.Choice != "" {
		t.Fatalf("the session says %+v", plain.HandOver)
	}
}

func TestAHandOverNeverAllowsMore(t *testing.T) {
	t.Parallel()
	for _, one := range []struct{ own, most, want string }{
		{"ask", "", "ask"}, {"edit", "", "edit"}, {"read_only", "edit", "read_only"}, {"ask", "edit", "ask"},
		{"edit", "ask", "ask"}, {"edit", "read_only", "read_only"}, {"edit", "edit", "edit"},
		{"auto", "", "auto"}, {"auto", "ask", "ask"}, {"auto", "edit", "edit"}, {"auto", "read_only", "read_only"}, {"auto", "auto", "auto"},
		{"edit", "auto", "edit"}, {"ask", "auto", "ask"}, {"read_only", "auto", "read_only"},
		{"unknown", "", "read_only"}, {"unknown", "auto", "read_only"}, {"auto", "unknown", "read_only"}, {"", "edit", "read_only"},
	} {
		if got := narrower(one.own, one.most); got != one.want {
			t.Errorf("%s with at most %q is %s, want %s", one.own, one.most, got, one.want)
		}
	}
}

func TestAPlanThatIsNotApprovedStaysAPlan(t *testing.T) {
	t.Parallel()
	for canPlan, starts := range map[bool]int{true: 2, false: 1} {
		b := newBench(t)
		b.handsOver("claude", nil)
		b.linked(workshop)
		session, _ := b.startWithAPlan(nil)
		b.compared(session.ID)
		b.offers(nodelink.AgentProvider{Name: "codex", Plans: canPlan})
		b.deliver(session.ID, state(1, 1, stateWorking), limited(2, stateIdle, b.reset()))
		b.handOver()
		if started := b.wantStarts(starts); !started.Plans {
			t.Fatalf("the agent started with %+v", started)
		}
	}
}

func TestNoSecondAgentStartsBeforeTheFirstOneStopped(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.node.stopErr = nodelink.ErrDisconnected
	b.handsOver("claude", nil)
	b.atLimit()
	b.handOver()
	b.wantStarts(1)
	b.node.stopErr = nil
	if err := b.service.launchLate(t.Context()); err != nil {
		t.Fatal(err)
	}
	b.wantStarts(2)
}

func TestTheOwnerGoesOnBeforeTheHandOver(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.node.stopErr = nodelink.ErrDisconnected
	first, second := b.handedOver()
	b.node.sendErr = nodelink.Errorf(nodelink.CodeNotFound, "the agent is not running")
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+first+"/messages", map[string]any{"text": "go on yourself"}).Code, http.StatusAccepted)
	b.wantStarts(2)
	b.node.stopErr = nil
	if err := b.service.launchLate(t.Context()); err != nil {
		t.Fatal(err)
	}
	b.wantStarts(2)
	if never := b.wantState(second, stateFailed); !strings.Contains(never.Failure, ownerGoesOn) {
		t.Fatalf("the second session failed because of %q", never.Failure)
	}
}

func TestTheNextAgentWorksInTheSameWorktree(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.makesWorktrees()
	b.offers(nodelink.AgentProvider{Name: "codex"})
	b.handsOver("claude", nil)
	b.linked(workshop)
	first := b.start(apart())[0].ID
	b.compared(first)
	b.deliver(first, state(1, 1, stateWorking), limited(2, stateIdle, b.reset()))
	b.handOver()
	if started := b.wantStarts(1); started.Provider != "codex" || started.Directory != apartFolder || started.Worktree != nil {
		t.Fatalf("the next agent started with %+v", started)
	}
	if status, _ := b.removeWorktree(first, true); status != http.StatusConflict {
		t.Fatalf("removing the worktree in use answers %d", status)
	}
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+first).Code, http.StatusConflict)
}

func TestTheRulesOfAHandOver(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	read := func() []AgentHandOverRule {
		response := b.phone.Get("/agent-hand-overs")
		coretest.WantStatus(t, response.Code, http.StatusOK)
		return coretest.Decode[AgentHandOverRuleList](t, response.Body.Bytes()).Items
	}
	if rules := read(); !slices.Equal(rules, []AgentHandOverRule{{Provider: "claude", Target: "codex"}, {Provider: "codex", Target: "claude"}}) {
		t.Fatalf("the rules begin as %+v", rules)
	}
	saved := b.handsOver("codex", map[string]any{"model": "opus", "effort": "low", "approvalPolicy": "read_only"})
	want := AgentHandOverRule{Provider: "codex", Target: "claude", Enabled: true, Model: "opus", Effort: "low", ApprovalPolicy: "read_only"}
	if rules := read(); saved != want || rules[1] != want {
		t.Fatalf("the rule is saved as %+v and read as %+v", saved, rules)
	}
	response := b.phone.Put("/agent-hand-overs/claude", map[string]any{"target": "claude", "enabled": true})
	coretest.WantStatus(t, response.Code, http.StatusUnprocessableEntity)
}

func TestALoopWaitsForTheResetAlsoWhenTheOtherAgentIsDone(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.handsOver("claude", nil)
	first := b.atLimit()
	b.deliver(first, looping(6, 1, b.hourly("a", 10*time.Minute)))
	b.handOver()
	b.turnEnds(b.session(first).HandOver.ToID, state(0, 1, stateIdle))
	b.goOn()
	if rests := b.session(first); rests.Continues != "" {
		t.Fatalf("the first session still waits: %+v", rests)
	}
	b.clock.advance(time.Hour)
	b.runLoops()
	if early := b.sends(); len(early) != 0 {
		t.Fatalf("at its limit the first agent got %+v", early)
	}
	b.clock.advance(2*time.Hour + loopGrace)
	b.runLoops()
	if rounds := b.sends(); len(rounds) != 1 || rounds[0].SessionID != first || rounds[0].Text != "look at the build" {
		t.Fatalf("after the reset the agents got %+v", rounds)
	}
}
