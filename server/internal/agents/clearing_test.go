package agents

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const doneCommit = "1111111111111111111111111111111111111111"

type clearing struct {
	*bench
	looks   *[]any
	cleared *[]any
	askedAt map[string]time.Time
}

func newClearing(t *testing.T) *clearing {
	t.Helper()
	b := newBench(t)
	b.makesWorktrees()
	b.fixture.Settings.Values.RemoveDoneWorktrees = true
	b.fixture.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityAgent: {workshop}}
	c := &clearing{bench: b, askedAt: map[string]time.Time{}}
	c.finds(nodelink.AgentDoneLeftover{Folder: apartFolder, Commit: doneCommit, Conversations: []string{"by-hand"}})
	c.cleared = b.answerWith(nodelink.MethodAgentClear, nodelink.AgentLeftoverCleared{Removed: true}, nil)
	return c
}

func (c *clearing) finds(worktrees ...nodelink.AgentDoneLeftover) {
	c.looks = c.answerWith(nodelink.MethodAgentDone, nodelink.AgentDoneLeftovers{Worktrees: worktrees}, nil)
}

func (c *clearing) turn() (looks, cleared int) {
	c.t.Helper()
	before, gone := len(*c.looks), len(*c.cleared)
	c.service.clearAll(c.t.Context(), c.askedAt)
	return len(*c.looks) - before, len(*c.cleared) - gone
}

func (c *clearing) archive(id string) {
	c.t.Helper()
	coretest.WantStatus(c.t, c.phone.Patch("/agent-sessions/"+id, map[string]any{"archived": true}).Code, http.StatusOK)
}

func (c *clearing) rest(id, conversation string) {
	c.t.Helper()
	event := state(1, 1, stateIdle)
	event.ResumeToken = conversation
	c.deliver(id, event)
}

func (c *clearing) write(query string, arguments ...any) {
	c.t.Helper()
	if _, err := c.fixture.Dependencies.Database.Exec(c.t.Context(), query, arguments...); err != nil {
		c.t.Fatal(err)
	}
}

func TestAFinishedWorktreeGoesOnceADay(t *testing.T) {
	t.Parallel()
	c := newClearing(t)
	if looks, cleared := c.turn(); looks != 1 || cleared != 1 {
		t.Fatalf("the first time it asked %d times and removed %d", looks, cleared)
	}
	if asked := (*c.cleared)[0]; asked != (nodelink.AgentLeftoverToClear{Folder: apartFolder, Commit: doneCommit}) {
		t.Fatalf("it removes %+v", asked)
	}
	if entries := c.fixture.Audit.Entries(); !slices.Equal(entries, []coretest.AuditEntry{{Action: clearWorktreeAction, Target: workshop, Outcome: core.Succeeded}}) {
		t.Fatalf("the audit log has %+v", entries)
	}
	c.clock.advance(23 * time.Hour)
	if looks, _ := c.turn(); looks != 0 {
		t.Fatal("it asked again on the same day")
	}
	c.clock.advance(time.Hour)
	if looks, cleared := c.turn(); looks != 1 || cleared != 1 {
		t.Fatalf("the next day it asked %d times and removed %d", looks, cleared)
	}
}

func TestASessionThatIsNotArchivedHoldsAWorktree(t *testing.T) {
	t.Parallel()
	const worked = "worked-there"
	for name, prepare := range map[string]func(c *clearing) (sessionID string){
		"it works there": func(c *clearing) string {
			id := c.start(apart())[0].ID
			c.rest(id, "own")
			return id
		},
		"it works in a folder of it": func(c *clearing) string {
			id := c.startAt(workshop, apartFolder+"/server").ID
			c.rest(id, "own")
			return id
		},
		"its conversation was there": func(c *clearing) string {
			id := c.startOne().ID
			c.rest(id, worked)
			return id
		},
		"an earlier conversation of it was there": func(c *clearing) string {
			id := c.startOne().ID
			c.rest(id, "own")
			c.write("INSERT INTO agent_tokens (session_id, conversation, at, input, cache_write, cache_read, output) VALUES ($1, $2, now(), 1, 1, 1, 1)", id, worked)
			return id
		},
		"a helper of it was there": func(c *clearing) string {
			told := c.withHelpers()
			told.send(helperBegins(worked), helperTurns(worked, "finished", ""))
			told.send(nodelink.AgentEvent{Kind: "state", State: stateIdle, ResumeToken: "own"})
			return told.id
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newClearing(t)
			id := prepare(c)
			c.finds(nodelink.AgentDoneLeftover{Folder: apartFolder, Commit: doneCommit, Conversations: []string{"by-hand", worked}})
			if looks, cleared := c.turn(); looks != 1 || cleared != 0 {
				t.Fatalf("it asked %d times and removed %d", looks, cleared)
			}
			c.archive(id)
			c.clock.advance(clearingEvery)
			if _, cleared := c.turn(); cleared != 1 {
				t.Fatalf("after it is archived it removed %d", cleared)
			}
		})
	}
}

func TestASessionElsewhereHoldsNothing(t *testing.T) {
	t.Parallel()
	c := newClearing(t)
	c.rest(c.startAt(workshop, "/work/.worktrees/fix").ID, "own")
	c.startAt(attic, apartFolder)
	if _, cleared := c.turn(); cleared != 1 {
		t.Fatalf("it removed %d", cleared)
	}
}

func TestNothingIsRemovedWhenTheOwnerSaysNo(t *testing.T) {
	t.Parallel()
	c := newClearing(t)
	c.fixture.Settings.Values.RemoveDoneWorktrees = false
	if looks, cleared := c.turn(); looks+cleared != 0 {
		t.Fatalf("it asked %d times and removed %d", looks, cleared)
	}
	c.fixture.Settings.Values.RemoveDoneWorktrees = true
	if looks, _ := c.turn(); looks != 1 {
		t.Fatal("it does not begin after the owner said yes")
	}
}

func TestAComputerThatCannotAnswerIsAskedAgainInAnHour(t *testing.T) {
	t.Parallel()
	for name, one := range map[string]struct {
		answer  nodelink.AgentDoneLeftovers
		failure error
		again   int
	}{
		"heavy work runs":  {answer: nodelink.AgentDoneLeftovers{Busy: true}, again: 1},
		"it is away":       {failure: nodelink.ErrDisconnected, again: 1},
		"it cannot look":   {failure: nodelink.Errorf(nodelink.CodeUnavailable, "no Git"), again: 1},
		"it is older":      {failure: nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown")},
		"nothing is there": {},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newClearing(t)
			c.looks = c.answerWith(nodelink.MethodAgentDone, one.answer, one.failure)
			if looks, cleared := c.turn(); looks != 1 || cleared != 0 {
				t.Fatalf("it asked %d times and removed %d", looks, cleared)
			}
			c.clock.advance(time.Hour)
			if looks, _ := c.turn(); looks != one.again {
				t.Fatalf("an hour later it asked %d times, want %d", looks, one.again)
			}
		})
	}
}

func TestOneWorktreeThatCannotGoDoesNotHoldTheOthers(t *testing.T) {
	t.Parallel()
	c := newClearing(t)
	c.finds(nodelink.AgentDoneLeftover{Folder: "/work/a", Commit: doneCommit}, nodelink.AgentDoneLeftover{Folder: "/work/b", Commit: doneCommit})
	c.cleared = c.answerWith(nodelink.MethodAgentClear, nil, nodelink.Errorf(nodelink.CodeUnavailable, "Git failed"))
	if _, cleared := c.turn(); cleared != 2 {
		t.Fatalf("it tried %d worktrees", cleared)
	}
	c.clock.advance(time.Hour)
	if looks, _ := c.turn(); looks != 0 {
		t.Fatal("it tries again every hour")
	}
	c.clock.advance(clearingEvery)
	c.cleared = c.answerWith(nodelink.MethodAgentClear, nil, nodelink.ErrDisconnected)
	if _, cleared := c.turn(); cleared != 1 {
		t.Fatalf("it asked a computer that is away %d times", cleared)
	}
}

func TestASessionKnowsThatItsWorktreeWentAndCameBack(t *testing.T) {
	t.Parallel()
	c := newClearing(t)
	id := c.start(apart())[0].ID
	c.rest(id, "own")
	c.archive(id)
	before := len(c.fixture.Events.Published())
	c.turn()
	if session := c.session(id); !session.Worktree.Removed {
		t.Fatalf("its worktree is %+v", session.Worktree)
	}
	if !slices.Contains(c.fixture.Events.Published()[before:], events.AgentSessionUpdated) {
		t.Fatal("no app hears of it")
	}
	wanted := map[string]any{"nodeId": workshop, "folder": apartFolder}
	asked := c.answerWith(nodelink.MethodAgentBringBack, struct{}{}, nil)
	coretest.WantStatus(t, c.phone.Post("/agent-leftovers/bring-back", wanted).Code, http.StatusNoContent)
	if !slices.Equal(*asked, []any{nodelink.AgentLeftoverWanted{Folder: apartFolder}}) {
		t.Fatalf("the node was asked for %+v", *asked)
	}
	if session := c.session(id); session.Worktree.Removed {
		t.Fatal("its worktree is still told as removed")
	}
	if entries := c.fixture.Audit.Entries(); entries[len(entries)-1] != (coretest.AuditEntry{Action: bringBackWorktreeAction, Target: workshop, Outcome: core.Succeeded}) {
		t.Fatalf("the audit log has %+v", entries)
	}
}

func TestAWorktreeThatStaysChangesNoSession(t *testing.T) {
	t.Parallel()
	c := newClearing(t)
	id := c.start(apart())[0].ID
	c.rest(id, "own")
	c.archive(id)
	c.cleared = c.answerWith(nodelink.MethodAgentClear, nodelink.AgentLeftoverCleared{}, nil)
	if _, cleared := c.turn(); cleared != 1 || c.session(id).Worktree.Removed {
		t.Fatal("a worktree that the node kept is told as removed")
	}
}

func TestWhatIsGoneIsShownAndWhyItDoesNotComeBack(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	at := b.clock.read().UTC()
	b.answerWith(nodelink.MethodAgentLeftovers, nodelink.AgentLeftovers{Complete: true, Removed: []nodelink.AgentRemovedLeftover{
		{Folder: "/work/a", Repository: "/work/app", Branch: "fix", RemovedAt: at, SizeBytes: 7}, {Folder: ""}, {Folder: "/work/b", SizeBytes: -1},
	}}, nil)
	wanted := []RemovedWorktree{{Folder: "/work/a", Repository: "/work/app", Branch: "fix", RemovedAt: at, SizeBytes: 7}, {Folder: "/work/b"}}
	if shown := b.leftovers().Removed; !slices.Equal(shown, wanted) {
		t.Fatalf("the phone received %+v", shown)
	}
	for _, one := range []struct {
		failure error
		status  int
	}{
		{nodelink.Errorf(nodelink.CodeNotFound, "not removed"), http.StatusNotFound},
		{nodelink.Errorf(nodelink.CodeInvalid, "in use again"), http.StatusConflict},
		{nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown"), http.StatusConflict},
		{nodelink.ErrDisconnected, http.StatusServiceUnavailable},
	} {
		b.answerWith(nodelink.MethodAgentBringBack, nil, one.failure)
		coretest.WantStatus(t, b.phone.Post("/agent-leftovers/bring-back", map[string]any{"nodeId": workshop, "folder": "/work/a"}).Code, one.status)
	}
}
