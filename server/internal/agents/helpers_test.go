package agents

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func helperBegins(id string) nodelink.AgentEvent {
	return nodelink.AgentEvent{
		Kind: "tool", Tool: "Agent", Call: id, Action: "task", About: "Read the settings", Detail: "prompt: Read settings.json",
		Helper: &nodelink.AgentHelper{ID: id, Description: "Read the\nsettings\u202e", Kind: "Explore", Task: "Read settings.json\nand report."},
	}
}

func helperStep(id, kind, call, about, text string) nodelink.AgentEvent {
	return nodelink.AgentEvent{Kind: kind, Tool: "Read", Call: call, Action: "read", About: about, Text: text, HelperID: id}
}

func helperSays(id, text string) nodelink.AgentEvent {
	return nodelink.AgentEvent{Kind: "helper", HelperID: id, Text: text}
}

func helperTurns(id, state, text string) nodelink.AgentEvent {
	return nodelink.AgentEvent{Kind: "helper", HelperID: id, Text: text, Helper: &nodelink.AgentHelper{State: state}}
}

type toldEvents struct {
	bench *bench
	id    string
	last  int64
	run   int64
}

func (b *bench) withHelpers() *toldEvents {
	b.t.Helper()
	told := &toldEvents{bench: b, id: b.startOne().ID, run: 1}
	told.send(nodelink.AgentEvent{Kind: "state", State: stateWorking, ResumeToken: "token"})
	return told
}

func (t *toldEvents) send(sent ...nodelink.AgentEvent) {
	t.bench.t.Helper()
	sent = slices.Clone(sent)
	for index := range sent {
		t.last++
		sent[index].Number, sent[index].Run = t.last, t.run
	}
	if last := t.bench.deliver(t.id, sent...); last != t.last {
		t.bench.t.Fatalf("the hub has %d events, want %d", last, t.last)
	}
}

func (b *bench) helpersAfter(id string, revision int64) []AgentHelper {
	b.t.Helper()
	response := b.phone.Get(fmt.Sprintf("/agent-sessions/%s/helpers?after=%d", id, revision))
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentHelperList](b.t, response.Body.Bytes()).Items
}

func (b *bench) helper(id, helperID string) AgentHelper {
	b.t.Helper()
	response := b.phone.Get("/agent-sessions/" + id + "/helpers/" + helperID)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentHelper](b.t, response.Body.Bytes())
}

func (b *bench) helperEvents(id, helperID string) []AgentEvent {
	b.t.Helper()
	response := b.phone.Get("/agent-sessions/" + id + "/helpers/" + helperID + "/events?limit=500")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentEventList](b.t, response.Body.Bytes()).Items
}

func TestAHelperIsOneRowOfTheSession(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	told := b.withHelpers()
	told.send(helperBegins("a"), helperBegins("b"), helperStep("a", "tool", "r1", "settings.json", ""), helperStep("a", "result", "r1", "settings.json", "{}"))
	if session := b.session(told.id); session.Helpers != 2 || session.LastSequence != 3 || session.LastTool != "Agent" {
		t.Fatalf("the session has %d helpers, %d events and used %q last", session.Helpers, session.LastSequence, session.LastTool)
	}
	shown := b.events(told.id)
	helpers := b.helpersAfter(told.id, 0)
	if len(helpers) != 2 || shown[1].HelperID == "" || shown[1].HelperID == shown[2].HelperID {
		t.Fatalf("the helpers are %+v in %+v", helpers, shown)
	}
	at := slices.IndexFunc(helpers, func(helper AgentHelper) bool { return helper.ID == shown[1].HelperID })
	first := helpers[at]
	if first.Description != "Read the settings" || first.Kind != "Explore" || first.State != "working" || first.Steps != 1 || first.EndedAt != nil || first.Task != "" {
		t.Errorf("the helper is %+v", first)
	}
	if first.Newest == nil || *first.Newest != (AgentHelperStep{Action: "read", Tool: "Read", About: "settings.json"}) {
		t.Errorf("its newest step is %+v", first.Newest)
	}
	known := max(helpers[0].Revision, helpers[1].Revision)
	before := len(b.fixture.Events.Published())
	told.send(helperSays("a", "It is empty."), helperTurns("a", "finished", ""),
		nodelink.AgentEvent{Kind: "result", Tool: "Agent", Call: "a", Action: "task", Text: strings.Repeat("x", 5000), Helper: &nodelink.AgentHelper{ID: "a"}})
	changed := b.helpersAfter(told.id, known)
	if len(changed) != 1 || changed[0].ID != first.ID || changed[0].State != "finished" || changed[0].EndedAt == nil {
		t.Fatalf("what changed is %+v", changed)
	}
	if got := outline(b.helperEvents(told.id, first.ID)); !slices.Equal(got, []string{"tool ", "result {}", "message It is empty."}) {
		t.Errorf("the helper did %q", got)
	}
	if task := b.helper(told.id, first.ID).Task; task != "Read settings.json\nand report." {
		t.Errorf("its task is %q", task)
	}
	result := b.events(told.id)[3]
	if result.HelperID != first.ID || len(result.Text) > helperOutputLimit+100 {
		t.Errorf("the answer to the agent has %d characters and belongs to %q", len(result.Text), result.HelperID)
	}
	if b.session(told.id).Helpers != 1 {
		t.Error("the finished helper still counts")
	}
	if !slices.Contains(b.fixture.Events.Published()[before:], events.AgentHelperUpdated) {
		t.Error("nobody is told of the change")
	}
	before = len(b.fixture.Events.Published())
	told.send(nodelink.AgentEvent{Kind: "message", Text: "Done."})
	if slices.Contains(b.fixture.Events.Published()[before:], events.AgentHelperUpdated) {
		t.Error("a message of the agent is told as news of a helper")
	}
}

func TestAHelperNeverSpinsForever(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		end    func(b *bench, told *toldEvents)
		reason string
	}{
		"the agent failed": {func(_ *bench, told *toldEvents) {
			told.send(nodelink.AgentEvent{Kind: "state", State: stateFailed, Detail: "out of memory"})
		}, "out of memory"},
		"the computer restarted in a turn": {func(b *bench, _ *toldEvents) { b.sync("second") }, lostWithResume},
		"the computer restarted between two turns": {func(b *bench, told *toldEvents) {
			told.send(nodelink.AgentEvent{Kind: "state", State: stateIdle})
			b.sync("second")
		}, lostHelpers},
		"the agent starts again": {func(b *bench, told *toldEvents) {
			told.send(nodelink.AgentEvent{Kind: "state", State: stateIdle})
			b.node.sendErr = nodelink.Errorf(nodelink.CodeNotFound, "the agent is not running")
			coretest.WantStatus(b.t, b.phone.Post("/agent-sessions/"+told.id+"/messages", map[string]any{"text": "go on"}).Code, http.StatusAccepted)
		}, restartedHelpers},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			told := b.withHelpers()
			told.send(helperBegins("a"))
			test.end(b, told)
			helpers := b.helpersAfter(told.id, 0)
			if len(helpers) != 1 || helpers[0].State != "stopped" || helpers[0].Reason != test.reason || helpers[0].EndedAt == nil || b.session(told.id).Helpers != 0 {
				t.Fatalf("the helper is %+v", helpers)
			}
		})
	}
}

func (b *bench) sync(instance string) {
	b.t.Helper()
	if err := b.link(b.t.Context(), workshop, nodelink.MethodAgentSync, nodelink.AgentSync{Instance: instance}, nil); err != nil {
		b.t.Fatal(err)
	}
}

func TestAHelperGoesOnAndMayHaveHelpers(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	told := b.withHelpers()
	nested := helperBegins("b")
	nested.HelperID = "a"
	told.send(helperBegins("a"), nested, helperTurns("b", "finished", "3"), helperTurns("a", "finished", "Three."), helperTurns("a", "failed", "late"),
		nodelink.AgentEvent{Kind: "helper", HelperID: "a", Helper: &nodelink.AgentHelper{State: "working", Task: "Look again"}})
	helpers := b.helpersAfter(told.id, 0)
	outer := slices.IndexFunc(helpers, func(helper AgentHelper) bool { return helper.ParentID == "" })
	first, second := helpers[outer], helpers[1-outer]
	if first.State != "working" || first.EndedAt != nil || second.ParentID != first.ID || second.State != "finished" {
		t.Fatalf("the helpers are %+v", helpers)
	}
	steps := b.helperEvents(told.id, first.ID)
	if got := outline(steps); !slices.Equal(got, []string{"tool ", "message Three.", "prompt Look again"}) || steps[0].HelperID != second.ID {
		t.Errorf("the helper did %q, the first is %+v", got, steps[0])
	}
	if got := len(b.events(told.id)); got != 2 {
		t.Errorf("the session has %d events, want the state and one helper", got)
	}
}

func TestAHelperWithoutItsBeginningGetsARow(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	told := b.withHelpers()
	told.send(helperStep("lost", "tool", "r1", "a", ""), helperSays("lost", "hello"), helperTurns("lost", "finished", "x"))
	if helpers := b.helpersAfter(told.id, 0); len(helpers) != 0 {
		t.Fatalf("a helper that nobody began is %+v", helpers)
	}
	told.send(nodelink.AgentEvent{Kind: "helper", HelperID: "fork", Helper: &nodelink.AgentHelper{State: "working", Description: "Check the docs"}}, helperSays("fork", "Fine"))
	shown := b.events(told.id)
	if last := shown[len(shown)-1]; len(shown) != 2 || last.HelperID == "" || last.Action != "task" || last.About != "Check the docs" {
		t.Fatalf("the session shows %+v", shown)
	}
	told.run = 0
	told.send(helperBegins("old"))
	if helpers := b.helpersAfter(told.id, 0); helpers[len(helpers)-1].State != "stopped" {
		t.Errorf("a helper of an earlier run is %+v", helpers)
	}
}

func TestWhatHelpersDidStaysSmall(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	told := b.withHelpers()
	long, answer := strings.Repeat("x", 2*helperOutputLimit), strings.Repeat("y", 2*helperTextLimit)
	told.send(helperBegins("a"))
	steps := []nodelink.AgentEvent{}
	for number := range mostHelperEvents + 5 {
		steps = append(steps, helperStep("a", "result", fmt.Sprint(number), "a", long))
	}
	steps[0].Changes = []nodelink.AgentChange{{Kind: "change", Path: "a.go", Added: 1, Diff: strings.Repeat("+", 5000)}}
	for batch := range slices.Chunk(steps, 100) {
		told.send(batch...)
	}
	id := b.helpersAfter(told.id, 0)[0].ID
	kept := b.helper(told.id, id)
	if kept.RemovedThrough != 5 || kept.LastSequence != mostHelperEvents+5 {
		t.Fatalf("the helper keeps %+v", kept)
	}
	first := b.helperEvents(told.id, id)
	if first[0].Sequence != 6 || len(first[0].Text) > helperOutputLimit+100 {
		t.Errorf("the oldest step is %d with %d characters", first[0].Sequence, len(first[0].Text))
	}
	size := 0
	if err := b.fixture.Dependencies.Database.QueryRow(t.Context(), "SELECT sum(length(body) + length(detail) + coalesce(length(changes::text), 0)) FROM agent_helper_events").Scan(&size); err != nil {
		t.Fatal(err)
	}
	if size > helperFullLimit+mostHelperEvents*(helperShortLimit+100) {
		t.Errorf("one helper keeps %d characters", size)
	}
	told.send(helperTurns("a", "finished", answer))
	for _, name := range []string{"b", "c", "d", "e"} {
		told.send(helperBegins(name))
		for batch := range slices.Chunk(steps, 100) {
			for index := range batch {
				batch[index].HelperID = name
			}
			told.send(batch...)
		}
		told.send(helperTurns(name, "finished", "the answer of "+name))
	}
	oldest := b.helperEvents(told.id, id)
	if len(oldest) != 1 || oldest[0].Kind != "message" || len(oldest[0].Text) < helperTextLimit || len(oldest[0].Text) > helperTextLimit+100 {
		t.Errorf("the oldest helper keeps %d events", len(oldest))
	}
	if err := b.fixture.Dependencies.Database.QueryRow(t.Context(), "SELECT sum(size) FROM agent_helpers WHERE session_id = $1", told.id).Scan(&size); err != nil {
		t.Fatal(err)
	}
	if size > helperSessionLimit {
		t.Errorf("the helpers of the session keep %d characters", size)
	}
}

func TestASessionHasOnlySoManyHelpers(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	told := b.withHelpers()
	if _, err := b.fixture.Dependencies.Database.Exec(t.Context(), `INSERT INTO agent_helpers (session_id, key, description, kind, task, state, revision, started_at, ended_at)
		SELECT $1, 'old' || number, '', '', '', 'finished', number, now(), now() FROM generate_series(1, $2::int) number`, told.id, mostHelpers); err != nil {
		t.Fatal(err)
	}
	told.send(helperBegins("a"), helperStep("a", "tool", "r1", "a", ""))
	if shown := b.events(told.id); len(shown) != 2 || shown[1].HelperID != "" {
		t.Fatalf("the session shows %+v", shown)
	}
}

func TestOldOutputGoesWithItsHelpers(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	told := b.withHelpers()
	told.send(helperBegins("a"), helperSays("a", "hello"), nodelink.AgentEvent{Kind: "state", State: stateStopped})
	b.clock.advance(time.Hour)
	if err := b.service.forgetOutput(t.Context(), b.clock.read()); err != nil {
		t.Fatal(err)
	}
	if helpers := b.helpersAfter(told.id, 0); len(helpers) != 0 {
		t.Fatalf("the helpers are still there: %+v", helpers)
	}
}

func TestARequestTellsWhichHelperAsks(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	told := b.withHelpers()
	asked := b.askFor(nodelink.AgentApproval{
		ID: uuid.Must(uuid.NewV7()).String(), SessionID: told.id, Run: 1, Tool: "Bash", Summary: "command: make", AnswerSeconds: b.patience,
		Helper: &nodelink.AgentHelperName{Description: "Read\nthe settings\u202e", Kind: "Explore"},
	})
	if got := b.approval(asked.id).Helper; got == nil || *got != (AgentHelperName{Description: "Read the settings", Kind: "Explore"}) {
		t.Fatalf("the request comes from %+v", got)
	}
	until.True(b.t, "the push says so", func() bool {
		sent := b.fixture.Push.Sent()
		return len(sent) > 0 && strings.HasSuffix(sent[0].Body.String(), "waits for your answer: Bash, for a helper")
	})
	if code := b.decide(b.phone, asked.id, "allow", ""); code != http.StatusOK || !asked.wait(t).Allowed {
		t.Fatalf("the answer got %d", code)
	}
	plain := b.ask(told.id)
	if got := b.approval(plain.id).Helper; got != nil {
		t.Errorf("a request of the agent itself comes from %+v", got)
	}
}

func TestHelpersOfAnotherSessionStayHidden(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	told, other := b.withHelpers(), b.withHelpers()
	told.send(helperBegins("a"))
	id := b.helpersAfter(told.id, 0)[0].ID
	for _, path := range []string{
		"/agent-sessions/" + other.id + "/helpers/" + id, "/agent-sessions/" + other.id + "/helpers/" + id + "/events",
		"/agent-sessions/" + told.id + "/helpers/" + uuid.NewString(), "/agent-sessions/" + uuid.NewString() + "/helpers",
	} {
		coretest.WantStatus(t, b.phone.Get(path).Code, http.StatusNotFound)
	}
	if err := b.link(context.WithoutCancel(t.Context()), attic, nodelink.MethodAgentEvents, nodelink.AgentEvents{SessionID: told.id, Events: []nodelink.AgentEvent{
		{Number: told.last + 1, Run: 1, Kind: "helper", HelperID: "a", Text: "from another computer"},
	}}, nil); err == nil {
		t.Fatal("another computer wrote for the helper")
	}
}
