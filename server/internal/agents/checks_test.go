package agents

import (
	"net/http"
	"slices"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/ownerkey"
)

type checksBench struct {
	*bench
	id      string
	givers  *giving
	skipped []nodelink.AgentSkipChecks
	again   []nodelink.AgentCheckAgain
	event   int64
	refusal error
}

func newChecksBench(t *testing.T) *checksBench {
	t.Helper()
	b := &checksBench{bench: newBench(t), givers: new(giving), event: 2}
	b.service.UseGivers(b.givers)
	b.fixture.Nodes.Handlers[nodelink.MethodAgentAskOwner] = func(_ string, parameters any) (any, error) {
		asked, _ := parameters.(nodelink.AgentOwnerAsk)
		if string(asked.PublicKey) != "allowed" {
			return nodelink.AgentOwnerAsked{Program: "/bin/tsyn"}, nil
		}
		return nodelink.AgentOwnerAsked{Statement: &ownerkey.Statement{Action: ownerkey.WithoutChecks, Subject: asked.SessionID, About: asked.Language, Number: []byte{1}}}, nil
	}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentSkipChecks] = func(_ string, parameters any) (any, error) {
		asked, _ := parameters.(nodelink.AgentSkipChecks)
		b.skipped = append(b.skipped, asked)
		return nodelink.AgentChecksChanged{Event: b.event}, b.refusal
	}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentCheckAgain] = func(_ string, parameters any) (any, error) {
		asked, _ := parameters.(nodelink.AgentCheckAgain)
		b.again = append(b.again, asked)
		return nodelink.AgentChecksChanged{Event: b.event + 1}, b.refusal
	}
	b.connected(workshop, phone.DeviceID)
	b.id = b.startAt(workshop, "/work/app").ID
	b.deliver(b.id, state(1, 1, stateIdle))
	return b
}

func (b *checksBench) skip() int {
	b.t.Helper()
	return b.phone.Post("/agent-sessions/"+b.id+"/without-checks", map[string]any{"signature": []byte("signed")}).Code
}

func (b *checksBench) isWithout() bool {
	b.t.Helper()
	return b.session(b.id).WithoutChecks != nil
}

func (b *checksBench) skips() {
	b.t.Helper()
	coretest.WantStatus(b.t, b.skip(), http.StatusOK)
	if !b.isWithout() {
		b.t.Fatal("the session does not say that it works without checks")
	}
}

func (b *checksBench) audited(action string, outcome core.Outcome) bool {
	return slices.ContainsFunc(b.fixture.Audit.Entries(), func(entry coretest.AuditEntry) bool {
		return entry.Action == action && entry.Target == b.id && entry.Outcome == outcome
	})
}

func checksAgainAt(number, run int64) nodelink.AgentEvent {
	return nodelink.AgentEvent{Number: number, Run: run, Kind: kindState, Detail: "goes by its approval policy again", ChecksAgain: true}
}

func TestTheOwnerLetsAnAgentWorkWithoutChecks(t *testing.T) {
	t.Parallel()
	b := newChecksBench(t)
	ask := func(key string) OwnerQuestion {
		response := b.phone.Post("/agent-sessions/"+b.id+"/without-checks/question", "Accept-Language: mn", map[string]any{"publicKey": []byte(key)})
		coretest.WantStatus(t, response.Code, http.StatusOK)
		return coretest.Decode[OwnerQuestion](t, response.Body.Bytes())
	}
	if told := ask("other"); told.Statement != nil || told.Program != "/bin/tsyn" {
		t.Fatalf("for another key the phone got %+v", told)
	}
	if told := ask("allowed"); told.Program != "" || told.Statement == nil || told.Statement.Subject != b.id {
		t.Fatalf("the phone got %+v", told)
	}
	b.skips()
	if len(b.skipped) != 1 || b.skipped[0].SessionID != b.id || b.skipped[0].Run != 1 || string(b.skipped[0].Signature) != "signed" {
		t.Fatalf("the computer got %+v", b.skipped)
	}
	sent := b.fixture.Push.Sent()
	last := sent[len(sent)-1]
	if !last.Urgent || last.ExcludeDeviceID != phone.DeviceID || last.Data["sessionId"] != b.id || last.Body.String() != "Claude Code on workshop may do everything without asking now, allowed from phone" {
		t.Fatalf("the other devices got %+v", last)
	}
	if !b.audited(skipChecksAction, core.Succeeded) {
		t.Fatalf("the audit log has %+v", b.fixture.Audit.Entries())
	}
}

func TestEveryDeviceTurnsTheChecksOnAgain(t *testing.T) {
	t.Parallel()
	b := newChecksBench(t)
	b.skips()
	*b.givers = "only a phone can allow this"
	response := b.laptop.Delete("/agent-sessions/" + b.id + "/without-checks")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if b.isWithout() || len(b.again) != 1 || b.again[0].Run != 1 || !b.audited(checkAgainAction, core.Succeeded) {
		t.Fatalf("the computer was asked %+v and the session is %+v", b.again, b.session(b.id))
	}
}

func TestOnlyItsOwnerWritesToAnAgentWithoutChecks(t *testing.T) {
	t.Parallel()
	b := newChecksBench(t)
	b.connected(workshop, phone.DeviceID)
	path := "/agent-sessions/" + b.id + "/messages"
	say := func(key string) int {
		return b.laptop.Post(path, "Idempotency-Key: a-key-"+key, map[string]any{"text": "go on"}).Code
	}
	coretest.WantStatus(t, say("before"), http.StatusAccepted)
	b.skips()
	*b.givers = "only a phone or tablet can allow this"
	coretest.WantStatus(t, say("while"), http.StatusForbidden)
	coretest.WantStatus(t, b.laptop.Post(path, map[string]any{"text": "go on"}).Code, http.StatusForbidden)
	*b.givers = ""
	coretest.WantStatus(t, b.phone.Post(path, map[string]any{"text": "go on"}).Code, http.StatusAccepted)
	b.exec("UPDATE agent_sessions SET asked_login = 'other@example.com'")
	coretest.WantStatus(t, b.phone.Post(path, map[string]any{"text": "go on"}).Code, http.StatusForbidden)
	coretest.WantStatus(t, b.laptop.Delete("/agent-sessions/"+b.id+"/without-checks").Code, http.StatusOK)
	*b.givers = "only a phone or tablet can allow this"
	coretest.WantStatus(t, say("after"), http.StatusAccepted)
}

func TestOnlyItsOwnerAnswersAnAgentWithoutChecks(t *testing.T) {
	t.Parallel()
	b := newChecksBench(t)
	b.skips()
	b.deliver(b.id, state(3, 1, stateWorking))
	asked := b.request(b.id, kindQuestion, "Which?", secretQuestions...)
	*b.givers = "only a phone or tablet can allow this"
	coretest.WantStatus(t, b.reply(b.laptop, asked.id, "allow", inWords("my own"), picked(0)), http.StatusForbidden)
	coretest.WantStatus(t, b.decide(b.laptop, asked.id, "deny", "do this instead"), http.StatusForbidden)
	*b.givers = ""
	coretest.WantStatus(t, b.reply(b.phone, asked.id, "allow", inWords("my own"), picked(0)), http.StatusOK)
}

func TestOnlyWhoMayTrustAComputerLetsAnAgentSkipChecks(t *testing.T) {
	t.Parallel()
	b := newChecksBench(t)
	*b.givers = "only a phone or tablet can allow this"
	coretest.WantStatus(t, b.skip(), http.StatusForbidden)
	*b.givers = ""
	b.exec("UPDATE agent_sessions SET node_id = '" + phone.DeviceID + "'")
	coretest.WantStatus(t, b.skip(), http.StatusForbidden)
	b.exec("UPDATE agent_sessions SET node_id = '" + workshop + "', asked_login = 'other@example.com'")
	coretest.WantStatus(t, b.skip(), http.StatusForbidden)
	if len(b.skipped) > 0 || b.isWithout() || !b.audited(skipChecksAction, core.Refused) {
		t.Fatalf("the computer got %+v", b.skipped)
	}
}

func TestARefusalOfTheComputerChangesNothing(t *testing.T) {
	t.Parallel()
	b := newChecksBench(t)
	for _, test := range []struct {
		refusal error
		status  int
	}{
		{nodelink.Errorf(nodelink.CodeForbidden, "the signature does not fit"), http.StatusForbidden},
		{nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown"), http.StatusConflict},
		{nodelink.Errorf(nodelink.CodeNotFound, "not running"), http.StatusConflict},
	} {
		b.refusal = test.refusal
		coretest.WantStatus(t, b.skip(), test.status)
		if b.isWithout() {
			t.Fatalf("after %v the session says that it works without checks", test.refusal)
		}
	}
	if sent := b.fixture.Push.Sent(); slices.ContainsFunc(sent, func(message core.Message) bool { return message.Urgent }) {
		t.Fatalf("the devices got %+v", sent)
	}
}

func TestWhatIsNotSureIsShown(t *testing.T) {
	t.Parallel()
	b := newChecksBench(t)
	b.refusal = nodelink.ErrDisconnected
	response := b.phone.Post("/agent-sessions/"+b.id+"/without-checks", map[string]any{"signature": []byte("signed")})
	coretest.WantStatus(t, response.Code, http.StatusBadGateway)
	if told := coretest.Decode[huma.ErrorModel](t, response.Body.Bytes()); told.Detail != errMaySkipChecks.Error() || !b.isWithout() {
		t.Fatalf("the phone got %q", told.Detail)
	}
	if sent := b.fixture.Push.Sent(); !slices.ContainsFunc(sent, func(message core.Message) bool { return message.Urgent && message.ExcludeDeviceID == phone.DeviceID }) {
		t.Fatalf("the other devices got %+v", sent)
	}
	coretest.WantStatus(t, b.laptop.Delete("/agent-sessions/"+b.id+"/without-checks").Code, http.StatusBadGateway)
	if !b.isWithout() {
		t.Fatal("the session hides that the agent may work without checks")
	}
	b.refusal = nodelink.Errorf(nodelink.CodeNotFound, "not running")
	coretest.WantStatus(t, b.laptop.Delete("/agent-sessions/"+b.id+"/without-checks").Code, http.StatusOK)
	if b.isWithout() {
		t.Fatal("the checks did not come back")
	}
}

func TestAComputerOnlyTellsThatTheChecksAreBack(t *testing.T) {
	t.Parallel()
	b := newChecksBench(t)
	b.deliver(b.id, nodelink.AgentEvent{Number: 2, Run: 1, Kind: kindState, Detail: "may do everything without asking now, as you allowed with your fingerprint"})
	if b.isWithout() {
		t.Fatal("the hub took it from the report of a computer")
	}
	b.event = 4
	b.skips()
	b.deliver(b.id, checksAgainAt(3, 1))
	if !b.isWithout() {
		t.Fatal("an older report counted")
	}
	b.deliver(b.id, said(4, "at work"), checksAgainAt(5, 1))
	if b.isWithout() {
		t.Fatal("the report of the computer did not count")
	}
}

func TestTheChecksAreBackBeforeTheAnswerOfTheComputer(t *testing.T) {
	t.Parallel()
	b := newChecksBench(t)
	b.fixture.Nodes.Handlers[nodelink.MethodAgentSkipChecks] = func(string, any) (any, error) {
		b.deliver(b.id, said(2, "at work"), checksAgainAt(3, 1))
		return nodelink.AgentChecksChanged{Event: 2}, nil
	}
	coretest.WantStatus(t, b.skip(), http.StatusOK)
	if b.isWithout() {
		t.Fatal("the late answer turned it on again")
	}
}

func TestAnotherProgramOfTheSessionHasItsChecks(t *testing.T) {
	t.Parallel()
	for name, end := range map[string]func(b *checksBench){
		"the owner ends it": func(b *checksBench) {
			coretest.WantStatus(b.t, b.phone.Post("/agent-sessions/"+b.id+"/stop").Code, http.StatusAccepted)
		},
		"the computer restarts while it is idle": func(b *checksBench) {
			if err := b.link(b.t.Context(), workshop, nodelink.MethodAgentSync, nodelink.AgentSync{Instance: "second", KnowsMessages: true}, nil); err != nil {
				b.t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newChecksBench(t)
			b.skips()
			end(b)
			if b.isWithout() {
				t.Fatal("the session still says that it works without checks")
			}
			if last := b.events(b.id); !slices.ContainsFunc(last, func(event AgentEvent) bool { return event.Detail == checksAgain }) {
				t.Fatalf("the session shows %+v", last)
			}
			coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+b.id+"/messages", map[string]any{"text": "go on"}).Code, http.StatusAccepted)
			if b.isWithout() {
				t.Fatal("the next program works without checks")
			}
		})
	}
}

func TestWhatAnAgentWithoutChecksMayNot(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	b.service.UseDeviceTools(&readingTools{answer: core.DeviceAnswer{Text: "1 notification."}})
	b.fixture.Settings.Values.AgentsReadNotifications = true
	worker := b.hired("workshop", "fix")
	b.reports(workshop, worker, state(1, 1, stateIdle))
	b.exec("UPDATE agent_sessions SET without_checks_since = now()")
	b.refused(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "fix", Text: "go on"}, "only the owner can write to it")
	if answer := b.use(workshop, b.manager, nodelink.DeviceNotifications, struct{}{}); !answer.Failed || answer.Text != errNoNotifications.Error() {
		t.Fatalf("the agent read %+v", answer)
	}
}
