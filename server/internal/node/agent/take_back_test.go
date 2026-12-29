//go:build darwin || linux

package agent

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) takeBack(sessionID, state string) nodelink.AgentTakeBack {
	b.t.Helper()
	return b.askToTakeBack(nodelink.AgentTakeBackAsk{SessionID: sessionID, State: state})
}

func (b *bench) askToTakeBack(asked nodelink.AgentTakeBackAsk) nodelink.AgentTakeBack {
	b.t.Helper()
	return b.askBy(nodelink.MethodAgentTakeBack, asked)
}

func (b *bench) takeAllBack(sessionID, state string) nodelink.AgentTakeBack {
	b.t.Helper()
	return b.askBy(nodelink.MethodAgentTakeAllBack, nodelink.AgentTakeBackAsk{SessionID: sessionID, State: state})
}

func (b *bench) askBy(method string, asked nodelink.AgentTakeBackAsk) nodelink.AgentTakeBack {
	b.t.Helper()
	var answer nodelink.AgentTakeBack
	if err := b.call(method, asked, &answer); err != nil {
		b.t.Fatal(err)
	}
	return answer
}

func (b *bench) expectText(path, wanted string) {
	b.t.Helper()
	content, err := os.ReadFile(path)
	if err != nil || string(content) != wanted {
		b.t.Fatalf("%s holds %q instead of %q, %v", filepath.Base(path), content, wanted, err)
	}
}

func TestTheLastTurnIsTakenBackAndBroughtAgain(t *testing.T) {
	t.Parallel()
	for _, name := range []string{claudeName, codexName} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n", "gone.txt": "one\n"})
			request := b.request(name, folder, "run echo two >> a.txt")
			place, id := b.apart(request).Directory, request.SessionID
			b.turnsEnd(id, 1)
			b.say(id, "run echo three >> a.txt && echo new > b.txt && rm gone.txt")
			b.turnsEnd(id, 2)
			b.computer.Git(place, "commit", "-qam", "secret words")

			look := b.takeBack(id, "")
			if names := namesOf(look.Changes); look.Done || look.Obstacle != "" || look.Turn != 2 || look.TakesBack != 0 || look.Commits != 1 || look.Pushed != 0 ||
				!slices.Equal(names, []string{"change a.txt", "delete b.txt", "create gone.txt"}) {
				t.Fatalf("the look gives %+v", look)
			}
			b.expectText(filepath.Join(place, "a.txt"), "one\ntwo\nthree\n")
			if done := b.takeBack(id, look.State); !done.Done {
				t.Fatalf("the taking back gives %+v", done)
			}
			b.expectText(filepath.Join(place, "a.txt"), "one\ntwo\n")
			b.expectText(filepath.Join(place, "gone.txt"), "one\n")
			if exists(t, filepath.Join(place, "b.txt")) {
				t.Fatal("a file of the turn stays")
			}
			if last := b.computer.Git(place, "log", "-1", "--format=%s"); last != "secret words\n" {
				t.Fatalf("the last commit is %q", last)
			}
			turns := b.turnsOf(id).Turns
			if back := turns[len(turns)-1]; len(turns) != 3 || back.Number != 3 || back.TakesBack != 2 || back.Files != 3 || back.Ended.IsZero() {
				t.Fatalf("the turns are %+v", turns)
			}
			b.expectSpan(id, nodelink.AgentSpan{Turn: 3}, "change a.txt", "delete b.txt", "create gone.txt")

			again := b.takeBack(id, "")
			if again.Turn != 3 || again.TakesBack != 2 || again.State == look.State {
				t.Fatalf("the second look gives %+v", again)
			}
			if old := b.takeBack(id, look.State); old.Done || old.State != again.State {
				t.Fatalf("an old look gives %+v", old)
			}
			if done := b.takeBack(id, again.State); !done.Done {
				t.Fatalf("bringing it again gives %+v", done)
			}
			b.expectText(filepath.Join(place, "a.txt"), "one\ntwo\nthree\n")
			b.expectText(filepath.Join(place, "b.txt"), "new\n")
			b.say(id, "run echo four >> a.txt")
			if turns := b.turnsEnd(id, 5); turns[4].Number != 5 || turns[4].Files != 1 {
				t.Fatalf("after it the turns are %+v", turns)
			}
			if written := b.log.String(); strings.Contains(written, "secret words") || strings.Contains(written, "gone.txt") {
				t.Fatalf("the log tells what was changed: %s", written)
			}
		})
	}
}

func TestWhatChangedSinceTheLookIsLookedAtAgain(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n", "b.txt": "one\n"})
	request := b.request(claudeName, folder, "run echo two > a.txt && echo two > b.txt")
	place, id := b.apart(request).Directory, request.SessionID
	b.turnsEnd(id, 1)
	look := b.takeBack(id, "")
	agenttest.Write(t, filepath.Join(place, "a.txt"), "of the owner\n")
	next := b.takeBack(id, look.State)
	if next.Done || !slices.Equal(namesOf(next.Changes), []string{"change b.txt"}) ||
		!reflect.DeepEqual(next.Stays, []nodelink.AgentStaying{{Path: "a.txt", Reason: nodelink.StaysChangedLater}}) {
		t.Fatalf("after the owner wrote a file the answer is %+v", next)
	}
	b.expectText(filepath.Join(place, "b.txt"), "two\n")
	if done := b.takeBack(id, next.State); !done.Done {
		t.Fatalf("the taking back gives %+v", done)
	}
	b.expectText(filepath.Join(place, "a.txt"), "of the owner\n")
	b.expectText(filepath.Join(place, "b.txt"), "one\n")
}

func TestATurnThatTookOverMainLeavesTheWorkOfOthers(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n", "theirs.txt": "one\n"})
	request := b.request(claudeName, folder, "run echo two >> a.txt")
	place, id := b.apart(request).Directory, request.SessionID
	b.turnsEnd(id, 1)
	agenttest.Write(t, filepath.Join(folder, "theirs.txt"), "two\n")
	agenttest.Write(t, filepath.Join(folder, "new.txt"), "two\n")
	b.computer.Git(folder, "add", "-A")
	b.computer.Git(folder, "commit", "-qm", "theirs")
	b.say(id, "run echo three >> a.txt && git -c user.name=Agent -c user.email=agent@example.com commit -qam mine && git -c user.name=Agent -c user.email=agent@example.com merge -q --no-edit main")
	b.turnsEnd(id, 2)

	look := b.takeBack(id, "")
	if !slices.Equal(namesOf(look.Changes), []string{"change a.txt"}) || look.Arrived != 2 || look.Commits != 2 || len(look.Stays) != 0 {
		t.Fatalf("the look gives %+v", look)
	}
	if done := b.takeBack(id, look.State); !done.Done {
		t.Fatalf("the taking back gives %+v", done)
	}
	if left := b.computer.Git(place, "status", "--short"); left != " M a.txt\n" {
		t.Fatalf("after it Git says %q", left)
	}
}

func TestATurnIsTakenBackInAWorktreeMadeByHand(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	main := b.computer.Repository("app", map[string]string{"a.txt": "one\n", "in/b.txt": "one\n"})
	place := filepath.Join(main, ".worktrees", "hand")
	b.computer.Git(main, "worktree", "add", "-q", "-b", "hand", place)
	near := filepath.Join(main, ".worktrees", "hand too")
	b.computer.Git(main, "worktree", "add", "-q", "-b", "near", near)
	link := filepath.Join(b.computer.Home, "link")
	if err := os.Symlink(filepath.Join(place, "in"), link); err != nil {
		t.Fatal(err)
	}
	inMain := b.start(b.request(claudeName, main, "run echo two > a.txt"))
	b.turnsEnd(inMain, 1)
	id := b.start(b.request(claudeName, place, "run echo two > a.txt"))
	b.turnsEnd(id, 1)
	if b.turnsOf(inMain).Apart || !b.turnsOf(id).Apart {
		t.Error("the turns do not tell the worktree from the main folder")
	}
	for _, one := range []struct {
		asked  nodelink.AgentTakeBackAsk
		wanted string
	}{
		{nodelink.AgentTakeBackAsk{SessionID: inMain, AnyWorktree: true}, nodelink.ObstacleMainFolder},
		{nodelink.AgentTakeBackAsk{SessionID: id}, nodelink.ObstacleNoWorktree},
		{nodelink.AgentTakeBackAsk{SessionID: id, AnyWorktree: true, Others: []string{main, place}}, nodelink.ObstacleNotAlone},
		{nodelink.AgentTakeBackAsk{SessionID: id, AnyWorktree: true, Others: []string{link}}, nodelink.ObstacleNotAlone},
		{nodelink.AgentTakeBackAsk{SessionID: id, AnyWorktree: true, Others: []string{filepath.Join(place, "gone", "folder")}}, nodelink.ObstacleNotAlone},
	} {
		look := b.askToTakeBack(one.asked)
		if look.Obstacle != one.wanted || look.Done || len(look.Changes.Files) > 0 {
			t.Errorf("instead of %s the answer to %+v is %+v", one.wanted, one.asked, look)
		}
	}
	asked := nodelink.AgentTakeBackAsk{SessionID: id, AnyWorktree: true, Others: []string{main, near, filepath.Join(main, "gone")}}
	look := b.askToTakeBack(asked)
	if !slices.Equal(namesOf(look.Changes), []string{"change a.txt"}) {
		t.Fatalf("the look gives %+v", look)
	}
	asked.State, asked.Others = look.State, append(asked.Others, place)
	if late := b.askToTakeBack(asked); late.Done || late.Obstacle != nodelink.ObstacleNotAlone {
		t.Fatalf("after another session came the answer is %+v", late)
	}
	asked.Others = nil
	if done := b.askToTakeBack(asked); !done.Done {
		t.Fatalf("the taking back gives %+v", done)
	}
	b.expectText(filepath.Join(place, "a.txt"), "one\n")
	b.expectText(filepath.Join(main, "a.txt"), "two\n")
}

func TestNoTurnIsTakenBackWhereItMustNot(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n"})
	main := b.start(b.request(claudeName, folder, "run echo two > a.txt"))
	b.turnsEnd(main, 1)
	busy := b.request(claudeName, folder, "run echo two > a.txt\nsay ready\nawait")
	b.apart(busy)
	b.waitFor(busy.SessionID, "the agent waits", func(event nodelink.AgentEvent) bool { return event.Text == "ready" })
	quiet := b.request(claudeName, folder, "say hello")
	b.apart(quiet)
	b.turnsEnd(quiet.SessionID, 1)
	removed := b.request(claudeName, folder, "run echo two > a.txt")
	b.apart(removed)
	b.turnsEnd(removed.SessionID, 1)
	b.end(removed.SessionID)
	b.removeWorktree(removed.SessionID, true)
	for id, wanted := range map[string]string{
		main: nodelink.ObstacleNoWorktree, busy.SessionID: nodelink.ObstacleAtWork, quiet.SessionID: nodelink.ObstacleNothing,
		removed.SessionID: nodelink.ObstacleNoFolder, uuid.NewString(): nodelink.ObstacleNotBegun,
	} {
		for _, state := range []string{"", "1.a.b"} {
			if answer := b.takeBack(id, state); answer.Obstacle != wanted || answer.Done {
				t.Errorf("instead of %s the answer to %q is %+v", wanted, state, answer)
			}
		}
	}
	b.expectText(filepath.Join(folder, "a.txt"), "two\n")
}

func TestATurnIsTakenBackAfterItsAgentEnded(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n"})
	request := b.request(claudeName, folder, "run echo two > a.txt\nsay ready\nawait")
	place, id := b.apart(request).Directory, request.SessionID
	b.waitFor(id, "the agent waits", func(event nodelink.AgentEvent) bool { return event.Text == "ready" })
	b.end(id)
	if done := b.takeBack(id, b.takeBack(id, "").State); !done.Done {
		t.Fatalf("the taking back gives %+v", done)
	}
	b.expectText(filepath.Join(place, "a.txt"), "one\n")
	if turns := b.turnsOf(id).Turns; len(turns) != 2 || turns[0].Ended.IsZero() || turns[0].Files != 1 {
		t.Fatalf("the turns are %+v", turns)
	}
}

func TestTheAgentHearsOnceThatItsFilesWentBack(t *testing.T) {
	t.Parallel()
	for _, name := range []string{claudeName, codexName} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			request := b.request(name, b.computer.Repository("app", map[string]string{"a.txt": "one\n"}), "run echo two > a.txt")
			b.apart(request)
			id := request.SessionID
			toggle := func() {
				t.Helper()
				if done := b.takeBack(id, b.takeBack(id, "").State); !done.Done {
					t.Fatalf("the taking back gives %+v", done)
				}
			}
			heard := func(text string, turns int) int {
				t.Helper()
				b.say(id, text)
				b.turnsEnd(id, turns)
				events := b.hub.received(id)
				if !slices.ContainsFunc(events, func(event nodelink.AgentEvent) bool { return event.Kind == "prompt" && event.Text == text }) {
					t.Fatalf("the owner does not see %q as it was written", text)
				}
				return strings.Count(said(events, "message"), turnTakenBack)
			}
			b.turnsEnd(id, 1)
			toggle()
			toggle()
			if times := heard("recall", 4); times != 0 {
				t.Fatalf("after the changes came again the agent heard %d times that they are gone", times)
			}
			b.say(id, "run echo three > a.txt")
			b.turnsEnd(id, 5)
			toggle()
			b.say(id, "say one")
			b.turnsEnd(id, 7)
			if times := heard("recall", 8); times != 1 {
				t.Fatalf("the agent heard %d times that its files went back", times)
			}
		})
	}
}

func TestALaterRunHearsThatItsFilesWentBack(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.request(claudeName, b.computer.Repository("app", map[string]string{"a.txt": "one\n"}), "run echo two > a.txt")
	b.apart(request)
	id := request.SessionID
	b.turnsEnd(id, 1)
	b.end(id)
	if done := b.takeBack(id, b.takeBack(id, "").State); !done.Done {
		t.Fatalf("the taking back gives %+v", done)
	}
	request.Run, request.Prompt, request.LastEvent = 2, "recall", 100
	b.start(request)
	b.turnsEnd(id, 3)
	if answers := said(b.hub.received(id), "message"); !strings.Contains(answers, turnTakenBack) {
		t.Fatalf("the agent recalls %q", answers)
	}
}
