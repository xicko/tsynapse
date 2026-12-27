//go:build darwin || linux

package agent

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) turnsOf(sessionID string) nodelink.AgentTurns {
	b.t.Helper()
	var found nodelink.AgentTurns
	if err := b.call(nodelink.MethodAgentTurns, nodelink.AgentTurnsAsk{SessionID: sessionID}, &found); err != nil {
		b.t.Fatal(err)
	}
	return found
}

func (b *bench) turnsEnd(sessionID string, wanted int) []nodelink.AgentTurn {
	b.t.Helper()
	var found []nodelink.AgentTurn
	until.True(b.t, fmt.Sprintf("%d turns are over", wanted), func() bool {
		found = b.turnsOf(sessionID).Turns
		return len(found) == wanted && !found[wanted-1].Ended.IsZero()
	})
	return found
}

func (b *bench) expectSpan(sessionID string, asked nodelink.AgentSpan, wanted ...string) {
	b.t.Helper()
	var found nodelink.AgentChanges
	if err := b.call(nodelink.MethodAgentTurnChanges, nodelink.AgentTurnChangesAsk{SessionID: sessionID, AgentSpan: asked}, &found); err != nil {
		b.t.Fatal(err)
	}
	if names := namesOf(found); found.Obstacle != "" || !slices.Equal(names, wanted) {
		b.t.Fatalf("%+v changed %q instead of %q (%s)", asked, names, wanted, found.Obstacle)
	}
}

func TestEachTurnShowsWhatItChanged(t *testing.T) {
	t.Parallel()
	for _, name := range []string{claudeName, codexName} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n"})
			agenttest.Write(t, filepath.Join(folder, "before.txt"), "the owner was here\n")
			id := b.start(b.request(name, folder, "run echo two >> a.txt"))
			b.turnsEnd(id, 1)
			agenttest.Write(t, filepath.Join(folder, "between.txt"), "the owner was here too\n")
			b.executor.tracker.setPace(id, pace{})
			b.say(id, "run echo three >> a.txt && echo new > b.txt")
			b.turnsEnd(id, 2)
			b.say(id, "say secret words")
			turns := b.turnsEnd(id, 3)

			b.expectSpan(id, nodelink.AgentSpan{Turn: 1}, "change a.txt")
			b.expectSpan(id, nodelink.AgentSpan{Turn: 2}, "change a.txt", "create b.txt")
			b.expectSpan(id, nodelink.AgentSpan{Turn: 3})
			b.expectSpan(id, nodelink.AgentSpan{After: 1}, "change a.txt", "create b.txt", "create between.txt")
			b.expectSpan(id, nodelink.AgentSpan{After: 3})
			b.expectChanges(id, "change a.txt", "create b.txt", "create between.txt")

			second := turns[1]
			if second.Number != 2 || second.Prompt != "run echo three >> a.txt && echo new > b.txt" || second.Files != 2 || second.Added != 2 || second.Removed != 0 || second.Began.IsZero() {
				t.Fatalf("the second turn is %+v", second)
			}
			var change nodelink.AgentChange
			asked := nodelink.AgentTurnDiff{AgentDiff: nodelink.AgentDiff{SessionID: id, Path: "a.txt"}, AgentSpan: nodelink.AgentSpan{Turn: 2}}
			if err := b.call(nodelink.MethodAgentTurnDiff, asked, &change); err != nil {
				t.Fatal(err)
			}
			if change.Diff != "@@ -1,2 +1,3 @@\n one\n two\n+three" || change.Added != 1 {
				t.Fatalf("the diff of the second turn is %+v", change)
			}
			if written := b.log.String(); strings.Contains(written, "secret words") || strings.Contains(written, "a.txt") {
				t.Fatalf("the log tells what was said or changed: %s", written)
			}
		})
	}
}

func TestWhatCameWithMainIsNotOfTheSession(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n", "both.txt": "one\n2\n3\n4\n5\n6\n", "theirs.txt": "one\n"})
	request := b.request(claudeName, folder, "run echo two >> a.txt")
	b.apart(request)
	id := request.SessionID
	b.turnsEnd(id, 1)
	agenttest.Write(t, filepath.Join(folder, "both.txt"), "theirs\n2\n3\n4\n5\n6\n")
	agenttest.Write(t, filepath.Join(folder, "theirs.txt"), "two\n")
	b.computer.Git(folder, "commit", "-qam", "theirs")
	b.say(id, "run echo mine >> both.txt && git -c user.name=Agent -c user.email=agent@example.com commit -qam mine && git -c user.name=Agent -c user.email=agent@example.com merge -q --no-edit main")
	if turn := b.turnsEnd(id, 2)[1]; turn.Files != 1 || turn.Added != 1 || turn.Removed != 0 {
		t.Fatalf("the turn is %+v", turn)
	}
	b.expectSpan(id, nodelink.AgentSpan{Turn: 2}, "change both.txt")
	b.expectSpan(id, nodelink.AgentSpan{After: 1}, "change both.txt")
	if whole := b.changesOf(id); !slices.Equal(namesOf(whole), []string{"change a.txt", "change both.txt"}) || whole.LeftOut != 1 || whole.Added != 2 {
		t.Fatalf("the changes are %+v", whole)
	}
	for method, asked := range map[string]any{
		nodelink.MethodAgentDiff:     nodelink.AgentDiff{SessionID: id, Path: "both.txt"},
		nodelink.MethodAgentTurnDiff: nodelink.AgentTurnDiff{AgentDiff: nodelink.AgentDiff{SessionID: id, Path: "both.txt"}, AgentSpan: nodelink.AgentSpan{Turn: 2}},
	} {
		var change nodelink.AgentChange
		if err := b.call(method, asked, &change); err != nil || change.Diff != "@@ -4,3 +4,4 @@ theirs\n 4\n 5\n 6\n+mine" {
			t.Errorf("%s gives %+v, %v", method, change, err)
		}
	}
}

func TestTheRunningTurnIsComparedWithTheFolder(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n"})
	id := b.start(b.request(claudeName, folder, "run echo two >> a.txt\nsay ready\nawait"))
	b.waitFor(id, "the agent waits", func(event nodelink.AgentEvent) bool { return event.Text == "ready" })
	if turns := b.turnsOf(id).Turns; len(turns) != 1 || !turns[0].Ended.IsZero() {
		t.Fatalf("the turns are %+v", turns)
	}
	b.expectSpan(id, nodelink.AgentSpan{Turn: 1}, "change a.txt")
	b.expectSpan(id, nodelink.AgentSpan{After: 1}, "change a.txt")
	agenttest.Write(t, filepath.Join(folder, "b.txt"), "new\n")
	b.expectSpan(id, nodelink.AgentSpan{Turn: 1}, "change a.txt", "create b.txt")
	b.executor.tracker.setPace(id, pace{})
	b.say(id, "run echo three > c.txt")
	if turns := b.turnsEnd(id, 1); turns[0].Files != 3 {
		t.Fatalf("a message into the running turn gives %+v", turns)
	}
}

func TestTurnsGoOnAfterTheNodeStartsAgain(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n"})
	request := b.request(claudeName, folder, "run echo two >> a.txt")
	id := b.start(request)
	b.turnsEnd(id, 1)
	b.say(id, "run echo half > half.txt\nsay ready\nawait")
	b.waitFor(id, "the agent waits", func(event nodelink.AgentEvent) bool { return event.Text == "ready" })
	b.unlink()
	b.unlink = func() {}
	b.executor.Close()

	next := newBench(t, b.computer, nil)
	next.link()
	request.Run, request.Prompt, request.LastEvent = 2, "run echo new > b.txt", 100
	next.start(request)
	turns := next.turnsEnd(id, 3)
	if turns[1].Ended.IsZero() || turns[2].Number != 3 {
		t.Fatalf("the turns are %+v", turns)
	}
	next.expectSpan(id, nodelink.AgentSpan{Turn: 1}, "change a.txt")
	next.expectSpan(id, nodelink.AgentSpan{Turn: 2}, "create half.txt")
	next.expectSpan(id, nodelink.AgentSpan{Turn: 3}, "create b.txt")
}

func TestTurnsInASlowRepositoryAreJoined(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n"})
	id := b.start(b.request(claudeName, folder, "run echo two >> a.txt"))
	b.turnsEnd(id, 1)
	b.executor.tracker.setPace(id, pace{finished: time.Now(), took: time.Hour})
	b.say(id, "run echo new > b.txt")
	b.turnsEnd(id, 2)
	b.expectSpan(id, nodelink.AgentSpan{Turn: 2}, "create b.txt")
	b.say(id, "run echo new > c.txt")
	b.waitFor(id, "the third turn", func(event nodelink.AgentEvent) bool { return event.Text == "run echo new > c.txt" })
	until.True(t, "the third turn joins the second", func() bool {
		turns := b.turnsOf(id).Turns
		return len(turns) == 2 && turns[1].Last == 3 && !turns[1].Ended.IsZero()
	})
	b.expectSpan(id, nodelink.AgentSpan{Turn: 2}, "create b.txt", "create c.txt")
	b.expectSpan(id, nodelink.AgentSpan{After: 2}, "create b.txt", "create c.txt")
	b.executor.tracker.setPace(id, pace{})
	b.say(id, "run echo new > d.txt")
	turns := b.turnsEnd(id, 3)
	if turns[1].Files != 2 || turns[2].Number != 4 {
		t.Fatalf("the turns are %+v", turns)
	}
	b.expectSpan(id, nodelink.AgentSpan{Turn: 4}, "create d.txt")
}

func TestATurnThatIsNotKnown(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	if found := b.turnsOf(uuid.NewString()); found.Obstacle != nodelink.ObstacleNotBegun {
		t.Fatalf("an unknown session gives %+v", found)
	}
	plain := b.start(b.request(claudeName, b.computer.Folder("plain"), "say hello"))
	b.waitForState(plain, stateIdle)
	if found := b.turnsOf(plain); found.Obstacle != nodelink.ObstacleNoRepository || len(found.Turns) > 0 {
		t.Fatalf("a plain folder gives %+v", found)
	}
	id := b.start(b.request(claudeName, b.computer.Repository("app", map[string]string{"a.txt": "one\n"}), "say ready\nawait"))
	b.waitFor(id, "the agent waits", func(event nodelink.AgentEvent) bool { return event.Text == "ready" })
	for _, asked := range []nodelink.AgentSpan{{}, {Turn: 7}, {After: 7}} {
		if err := b.call(nodelink.MethodAgentTurnChanges, nodelink.AgentTurnChangesAsk{SessionID: id, AgentSpan: asked}, nil); !nodelink.HasCode(err, nodelink.CodeNotFound) {
			t.Errorf("%+v gives %v", asked, err)
		}
		if err := b.call(nodelink.MethodAgentTurnDiff, nodelink.AgentTurnDiff{AgentDiff: nodelink.AgentDiff{SessionID: id, Path: "a.txt"}, AgentSpan: asked}, nil); !nodelink.HasCode(err, nodelink.CodeNotFound) {
			t.Errorf("the diff of %+v gives %v", asked, err)
		}
	}
}

func TestOldTurnsAndTheirStatesMakeRoom(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n"})
	id := b.start(b.request(claudeName, folder, "say hello"))
	b.turnsEnd(id, 1)
	tracker := b.executor.tracker
	for number := range turnsAtMost + 3 {
		agenttest.Write(t, filepath.Join(folder, "a.txt"), strings.Repeat(fmt.Sprintf("%d\n", number), 200))
		if err := tracker.note(id, func(ctx context.Context, n *notes) {
			n.Turns = append(n.Turns, turn{Number: int64(number + 2), From: n.Latest})
			n.end(ctx, time.Now())
		}); err != nil {
			t.Fatal(err)
		}
	}
	turns := b.turnsOf(id).Turns
	if len(turns) != turnsAtMost || turns[0].Number != 5 {
		t.Fatalf("%d turns are kept, the first is %d", len(turns), turns[0].Number)
	}
	if err := tracker.note(id, func(_ context.Context, n *notes) { n.Stored = 1 - turnsStored }); err != nil {
		t.Fatal(err)
	}
	if turns = b.turnsOf(id).Turns; len(turns) != 1 || turns[0].Number != turnsAtMost+4 {
		t.Fatalf("after the room ran out %d turns are kept: %+v", len(turns), turns)
	}
	b.expectSpan(id, nodelink.AgentSpan{Turn: turnsAtMost + 4}, "change a.txt")
	b.expectChanges(id, "change a.txt")
}
