//go:build darwin || linux

package agent

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestAWholeSessionIsTakenBackAndBroughtAgain(t *testing.T) {
	t.Parallel()
	for _, name := range []string{claudeName, codexName} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n", "gone.txt": "one\n", "mine.txt": "one\n"})
			request := b.request(name, folder, "run echo two >> a.txt && echo new > b.txt")
			place, id := b.apart(request).Directory, request.SessionID
			b.turnsEnd(id, 1)
			b.computer.Git(place, "commit", "-qam", "first")
			agenttest.Write(t, filepath.Join(place, "mine.txt"), "of the owner\n")
			b.say(id, "run echo three >> a.txt && rm gone.txt")
			b.turnsEnd(id, 2)

			look := b.takeAllBack(id, "")
			if look.Done || look.Obstacle != "" || look.Turn != 1 || look.Commits != 1 || !slices.Equal(namesOf(look.Changes), []string{"change a.txt", "delete b.txt", "create gone.txt"}) {
				t.Fatalf("the look gives %+v", look)
			}
			if done := b.takeAllBack(id, look.State); !done.Done {
				t.Fatalf("the taking back gives %+v", done)
			}
			b.expectText(filepath.Join(place, "a.txt"), "one\n")
			b.expectText(filepath.Join(place, "gone.txt"), "one\n")
			b.expectText(filepath.Join(place, "mine.txt"), "of the owner\n")
			if exists(t, filepath.Join(place, "b.txt")) {
				t.Fatal("a file of the first turn stays")
			}
			turns := b.turnsOf(id).Turns
			if back := turns[len(turns)-1]; len(turns) != 3 || back.TakesBack != 1 || back.TakesBackLast != 2 {
				t.Fatalf("the turns are %+v", turns)
			}
			if nothing := b.takeAllBack(id, ""); nothing.Obstacle != nodelink.ObstacleNothing {
				t.Fatalf("a second time gives %+v", nothing)
			}

			if done := b.takeBack(id, b.takeBack(id, "").State); !done.Done {
				t.Fatalf("bringing it again gives %+v", done)
			}
			b.expectText(filepath.Join(place, "a.txt"), "one\ntwo\nthree\n")
			b.expectText(filepath.Join(place, "b.txt"), "new\n")
			if exists(t, filepath.Join(place, "gone.txt")) {
				t.Fatal("a file that the second turn deleted is there")
			}
		})
	}
}

func TestTheAgentHearsThatAllItsWorkWentBack(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.request(claudeName, b.computer.Repository("app", map[string]string{"a.txt": "one\n"}), "run echo two > a.txt")
	b.apart(request)
	id := request.SessionID
	b.turnsEnd(id, 1)
	b.say(id, "run echo three > a.txt")
	b.turnsEnd(id, 2)
	if done := b.takeAllBack(id, b.takeAllBack(id, "").State); !done.Done {
		t.Fatalf("the taking back gives %+v", done)
	}
	b.say(id, "say one")
	b.turnsEnd(id, 4)
	b.say(id, "recall")
	b.turnsEnd(id, 5)
	if told := said(b.hub.received(id), "message"); strings.Count(told, allTakenBack) != 1 || strings.Contains(told, turnTakenBack) {
		t.Fatalf("the agent recalls %q", told)
	}
}

func TestWhatTheAgentHearsFollowsWhatIsBack(t *testing.T) {
	t.Parallel()
	own, last, all := turn{}, turn{TakesBack: 1}, turn{TakesBack: 1, TakesBackLast: 2}
	for _, one := range []struct {
		turns []turn
		told  string
	}{
		{[]turn{own}, ""},
		{[]turn{own, last}, turnTakenBack},
		{[]turn{own, last, last}, ""},
		{[]turn{own, all}, allTakenBack},
		{[]turn{own, all, last}, ""},
		{[]turn{own, last, all}, allTakenBack},
		{[]turn{own, last, all, last}, turnTakenBack},
		{[]turn{own, last, all, last, last}, allTakenBack},
		{[]turn{own, all, own}, ""},
		{[]turn{own, {TakesBack: 1, TakesBackLast: 2, Rewinds: true}}, ""},
	} {
		if told := (turnRecord{Turns: one.turns}).whatWentBack(); told != one.told {
			t.Errorf("after %+v the agent hears %q instead of %q", one.turns, told, one.told)
		}
	}
}

func TestASessionWhoseFirstTurnsAreForgottenIsNotTakenBack(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.request(claudeName, b.computer.Repository("app", map[string]string{"a.txt": "one\n"}), "run echo two > a.txt")
	b.apart(request)
	id := request.SessionID
	b.turnsEnd(id, 1)
	b.say(id, "run echo three > a.txt")
	b.turnsEnd(id, 2)
	kept, err := b.executor.tracker.turnsOf(id)
	if err != nil {
		t.Fatal(err)
	}
	kept.Turns = kept.Turns[1:]
	if err := b.executor.tracker.keepTurns(id, kept); err != nil {
		t.Fatal(err)
	}
	if look := b.takeAllBack(id, ""); look.Obstacle != nodelink.ObstacleStateGone {
		t.Fatalf("the look gives %+v", look)
	}
}
