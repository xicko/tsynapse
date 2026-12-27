package agents

import (
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const askerGonePush = "Stopped on workshop, it did not continue by itself"

var guest = identity.Caller{Login: "guest@example.com", DeviceID: "n8", DeviceName: "guest.example.ts.net"}

func (b *bench) takeAway(login string) {
	b.service.mayUse = func(caller identity.Caller) bool { return caller.Login != "" && caller.Login != login }
}

func (b *bench) wantNotContinued(id string) {
	b.t.Helper()
	if rests := b.session(id); rests.Continues != "" || !isResting(rests.State) {
		b.t.Fatalf("the session still goes on: %+v", rests)
	}
	if problems := b.problems(id); !slices.Equal(problems, []string{"Not continued by itself, because " + notAllowedReason}) {
		b.t.Fatalf("the session says %q", problems)
	}
}

func TestNothingGoesOnByItselfForALoginThatWasTakenAway(t *testing.T) {
	t.Parallel()
	t.Run("after a limit", func(t *testing.T) {
		t.Parallel()
		b := newBench(t)
		id := b.work()
		b.deliver(id, limited(4, stateIdle, b.reset()))
		b.takeAway(phone.Login)
		b.afterReset()
		b.wantNotContinued(id)
		if sent := b.sends(); len(sent) > 0 {
			t.Fatalf("the agent was asked with %+v", sent)
		}
		b.wantPushed(waitsFor3Hours, askerGonePush)
	})
	t.Run("after a restart", func(t *testing.T) {
		t.Parallel()
		b := newBench(t)
		id := b.work()
		b.deliver(id, interrupted(4, 1, b.clock.read()))
		b.comesBack()
		b.takeAway(phone.Login)
		b.goOn()
		b.wantNotContinued(id)
		b.wantStarts(1)
	})
	t.Run("at a hand-over", func(t *testing.T) {
		t.Parallel()
		b := newBench(t)
		b.handsOver("claude", nil)
		id := b.atLimit()
		b.takeAway(phone.Login)
		b.handOver()
		b.wantNotContinued(id)
		b.wantStarts(1)
		if told := b.session(id).HandOver; told != nil {
			t.Fatalf("the session was handed over: %+v", told)
		}
		b.wantPushed(askerGonePush)
	})
	t.Run("when the next agent starts late", func(t *testing.T) {
		t.Parallel()
		b := newBench(t)
		b.node.stopErr = nodelink.ErrDisconnected
		_, second := b.handedOver()
		b.node.stopErr = nil
		b.takeAway(phone.Login)
		if err := b.service.launchLate(t.Context()); err != nil {
			t.Fatal(err)
		}
		b.wantStarts(1)
		if never := b.wantState(second, stateFailed); never.Failure != "not started, because "+notAllowedReason {
			t.Fatalf("the second session failed because of %q", never.Failure)
		}
	})
}

func TestAManagerOfALoginThatWasTakenAwayGivesNoWork(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	worker := b.hired("attic", "fix")
	b.takeAway(phone.Login)
	b.refused(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "attic", Name: "second", Task: "Go on."}, string(errAskerGone))
	b.refused(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "fix", Text: "Go on."}, string(errAskerGone))
	b.rests()
	pushed := len(b.pushed())
	b.finishes(worker, "Done.")
	b.tells()
	if sent := b.sentTo(b.manager); len(sent) > 0 {
		t.Fatalf("the manager was woken with %q", sent)
	}
	if told := b.pushed(); len(told) != pushed+1 || told[pushed] != "Finished on attic" {
		t.Fatalf("the owner got %q", told[pushed:])
	}
}

func TestWhoeverAskedLastCounts(t *testing.T) {
	t.Parallel()
	ways := map[string]func(b *bench, id string){
		"a message": func(b *bench, id string) {
			b.say(coretest.Serve(b.t, b.service, guest), id, "message-1", "go on", http.StatusAccepted)
		},
		"a message without a key": func(b *bench, id string) {
			response := coretest.Serve(b.t, b.service, guest).Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "go on"})
			coretest.WantStatus(b.t, response.Code, http.StatusAccepted)
		},
	}
	for name, ask := range ways {
		for _, gone := range []string{phone.Login, guest.Login} {
			t.Run(name+" without "+gone, func(t *testing.T) {
				t.Parallel()
				b := newBench(t)
				b.linked(workshop)
				id := b.work()
				b.takeAway("")
				ask(b, id)
				asked := len(b.sends())
				b.deliver(id, limited(4, stateIdle, b.reset()))
				b.takeAway(gone)
				b.afterReset()
				if gone == guest.Login {
					b.wantNotContinued(id)
				} else if sent := b.sends(); len(sent) != asked+1 {
					t.Fatalf("the agent was asked %d times, want %d", len(sent), asked+1)
				}
			})
		}
	}
}

func TestTheNextAgentAndAWorkerWorkForTheSameLogin(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	_, second := b.handedOver()
	b.wantAsker(second, phone.Login)

	crew := newCrewBench(t)
	worker := crew.hired("attic", "fix")
	crew.wantAsker(worker.ID, phone.Login)
	crew.takeAway("")
	crew.say(coretest.Serve(t, crew.service, guest), crew.manager.ID, "message-1", "go on", http.StatusAccepted)
	crew.manage(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "fix", Text: "Go on."})
	crew.wantAsker(worker.ID, guest.Login)
}

func (b *bench) wantAsker(id, login string) {
	b.t.Helper()
	var asker string
	if err := b.fixture.Dependencies.Database.QueryRow(b.t.Context(), "SELECT asked_login FROM agent_sessions WHERE id = $1", id).Scan(&asker); err != nil {
		b.t.Fatal(err)
	}
	if asker != login {
		b.t.Fatalf("the session works for %q, want %q", asker, login)
	}
}
