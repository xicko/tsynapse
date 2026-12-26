//go:build darwin || linux

package agent

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) answersOf(sessionID string, count int) []nodelink.AgentAnswerPlace {
	b.t.Helper()
	var places []nodelink.AgentAnswerPlace
	until.True(b.t, "the answers have a place", func() bool {
		places = nil
		for _, event := range b.hub.received(sessionID) {
			if event.Place != nil {
				places = append(places, *event.Place)
			}
		}
		return len(places) == count
	})
	return places
}

func (b *bench) twoAnswers(provider, folder string) (sessionID string, places []nodelink.AgentAnswerPlace) {
	b.t.Helper()
	sessionID = b.start(b.request(provider, folder, "say apple"))
	b.answersOf(sessionID, 1)
	b.say(sessionID, "say banana")
	return sessionID, b.answersOf(sessionID, 2)
}

func forkOf(sessionID string, place nodelink.AgentAnswerPlace, newest bool) nodelink.AgentFork {
	return nodelink.AgentFork{SessionID: sessionID, Conversation: place.Conversation, At: place.At, Newest: newest}
}

func (b *bench) obstacle(provider string, fork nodelink.AgentFork, worktree bool) string {
	b.t.Helper()
	var checked nodelink.AgentForkChecked
	if err := b.call(nodelink.MethodAgentCheckFork, nodelink.AgentForkCheck{Provider: provider, Fork: fork, Worktree: worktree}, &checked); err != nil {
		b.t.Fatal(err)
	}
	return checked.Obstacle
}

func (b *bench) goOnFrom(provider, folder, prompt string, fork nodelink.AgentFork) []nodelink.AgentEvent {
	b.t.Helper()
	if obstacle := b.obstacle(provider, fork, false); obstacle != "" {
		b.t.Fatalf("%s cannot go on: %s", provider, obstacle)
	}
	request := b.request(provider, folder, prompt)
	request.Fork = &fork
	if err := b.call(nodelink.MethodAgentStartForked, request, nil); err != nil {
		b.t.Fatal(err)
	}
	return b.waitForState(request.SessionID, stateIdle)
}

func said(events []nodelink.AgentEvent, kind string) string {
	var lines []string
	for _, event := range events {
		if event.Kind == kind {
			lines = append(lines, event.Text)
		}
	}
	return strings.Join(lines, "\n")
}

func contentOf(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestANewSessionKnowsEverythingUpToItsAnswer(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for _, provider := range []string{claudeName, codexName} {
		t.Run(provider, func(t *testing.T) {
			folder := b.computer.Folder(provider)
			source, places := b.twoAnswers(provider, folder)
			kept := agenttest.ConversationIn(provider, places[0].Conversation)
			before := contentOf(t, kept)
			for _, newest := range []bool{true, false} {
				place := places[0]
				if newest {
					place = places[1]
				}
				events := b.goOnFrom(provider, folder, "recall", forkOf(source, place, newest))
				answer := said(events, "message")
				if !strings.Contains(answer, "say apple | apple") || strings.Contains(answer, "banana") != newest {
					t.Errorf("newest = %v: the new session %s", newest, answer)
				}
				if !strings.Contains(answer, forkPreface) || said(events, "prompt") != "recall" {
					t.Errorf("newest = %v: the agent was told %s, the hub %q", newest, answer, said(events, "prompt"))
				}
				if slices.ContainsFunc(events, func(event nodelink.AgentEvent) bool { return event.ResumeToken == places[0].Conversation }) {
					t.Errorf("newest = %v: the new session continues the old conversation", newest)
				}
			}
			if after := contentOf(t, kept); after != before {
				t.Errorf("the old conversation changed to %s", after)
			}
			b.say(source, "recall")
			b.answersOf(source, 3)
			if answers := said(b.hub.received(source), "message"); strings.Contains(answers, forkPreface) {
				t.Errorf("the old session knows of the new one: %s", answers)
			}
		})
	}
}

func TestOnlyAFinishedAnswerHasAPlace(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for _, provider := range []string{claudeName, codexName} {
		id := b.start(b.request(provider, b.computer.Folder(provider), "say half an answer\nhang"))
		b.waitFor(id, "a message", func(event nodelink.AgentEvent) bool { return event.Kind == "message" })
		if err := b.call(nodelink.MethodAgentInterrupt, nodelink.AgentInterrupt{SessionID: id, Run: 1}, nil); err != nil {
			t.Fatal(err)
		}
		for _, event := range b.waitForState(id, stateIdle) {
			if event.Place != nil {
				t.Errorf("%s: a stopped turn has the place %+v", provider, *event.Place)
			}
		}
	}
}

func TestWhatKeepsANewSessionFromAnAnswer(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for _, provider := range []string{claudeName, codexName} {
		source, places := b.twoAnswers(provider, b.computer.Folder(provider))
		if obstacle := b.obstacle(provider, forkOf(source, places[0], false), false); obstacle != "" {
			t.Errorf("%s: an earlier answer has the obstacle %q", provider, obstacle)
		}
		if obstacle := b.obstacle(provider, forkOf(source, places[1], true), true); obstacle != nodelink.ForkObstacleRemoved {
			t.Errorf("%s: without the worktree the obstacle is %q", provider, obstacle)
		}
		if err := os.Remove(agenttest.ConversationIn(provider, places[1].Conversation)); err != nil {
			t.Fatal(err)
		}
		if obstacle := b.obstacle(provider, forkOf(source, places[1], true), false); obstacle != nodelink.ForkObstacleGone {
			t.Errorf("%s: without the conversation the obstacle is %q", provider, obstacle)
		}
	}
	request := b.request(claudeName, b.computer.Folder("refused"), "say hello")
	for _, fork := range []nodelink.AgentFork{
		{SessionID: uuid.NewString(), Conversation: "--dangerously-skip-permissions", Newest: true},
		{SessionID: uuid.NewString(), Conversation: uuid.NewString(), At: "../else"},
		{SessionID: uuid.NewString(), Conversation: uuid.NewString()},
	} {
		request.Fork = &fork
		if err := b.call(nodelink.MethodAgentStartForked, request, nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%+v: the start answers %v", fork, err)
		}
	}
}

func TestAnOlderClaudeGoesOnOnlyFromItsNewestAnswer(t *testing.T) {
	t.Parallel()
	const help = "  --fork-session  When resuming, create a new session ID"
	for version, want := range map[string]forkAbility{
		"2.1.357": {newest: true},
		"2.1.358": {newest: true, earlier: true},
		"2.2.0":   {newest: true, earlier: true},
	} {
		if has := claudeForksWith(help, version); has != want {
			t.Errorf("%s has %+v, want %+v", version, has, want)
		}
	}
	if has := claudeForksWith("", "2.1.358"); has != (forkAbility{}) {
		t.Errorf("without the option it has %+v", has)
	}
}

func TestANewSessionGetsItsOwnCopyOfAWorktree(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n", "gone.txt": "old\n", ".gitignore": ".env\n"})
	first := b.request(claudeName, folder, "say apple")
	old := b.apart(first)
	place := b.answersOf(first.SessionID, 1)[0]
	agenttest.Write(t, filepath.Join(old.Directory, "kept.txt"), "in a commit\n")
	b.computer.Git(old.Directory, "add", "-A")
	b.computer.Git(old.Directory, "commit", "-q", "-m", "second")
	agenttest.Write(t, filepath.Join(old.Directory, "a.txt"), "two\n")
	agenttest.Write(t, filepath.Join(old.Directory, "deep", "new.txt"), "new\n")
	agenttest.Write(t, filepath.Join(old.Directory, ".env"), "SECRET=1\n")
	if err := os.Remove(filepath.Join(old.Directory, "gone.txt")); err != nil {
		t.Fatal(err)
	}
	status := b.computer.Git(old.Directory, "status", "--porcelain")

	second := b.request(claudeName, folder, "folder\nrecall")
	fork := forkOf(first.SessionID, place, true)
	second.Fork, second.Worktree = &fork, &nodelink.AgentWorktreeWish{Name: "Again", From: old.Branch, Of: first.SessionID}
	var started nodelink.AgentStarted
	if err := b.call(nodelink.MethodAgentStartForked, second, &started); err != nil {
		t.Fatal(err)
	}
	made := *started.Worktree
	answer := said(b.waitForState(second.SessionID, stateIdle), "message")
	if made.Directory == old.Directory || made.Branch == old.Branch || !strings.Contains(answer, made.Directory+"\n") || !strings.Contains(answer, ownFolderPreface+made.Directory) {
		t.Fatalf("the new session works in %+v and says %s", made, answer)
	}
	for _, directory := range []string{old.Directory, made.Directory} {
		if now := b.computer.Git(directory, "status", "--porcelain"); now != status {
			t.Errorf("the status of %s is %q, want %q", directory, now, status)
		}
	}
	if contentOf(t, filepath.Join(made.Directory, "a.txt")) != "two\n" || contentOf(t, filepath.Join(made.Directory, "deep", "new.txt")) != "new\n" ||
		contentOf(t, filepath.Join(made.Directory, "kept.txt")) != "in a commit\n" {
		t.Error("the files are not as they are now")
	}
	if exists(t, filepath.Join(made.Directory, ".env")) {
		t.Error("a file that Git ignores came along")
	}
	b.expectChanges(second.SessionID)

	b.end(first.SessionID)
	b.removeWorktree(first.SessionID, true)
	third := b.request(claudeName, folder, "say hello")
	third.Fork, third.Worktree = second.Fork, second.Worktree
	if err := b.call(nodelink.MethodAgentStartForked, third, nil); !nodelink.HasCode(err, nodelink.CodeNotFound) {
		t.Errorf("without the old worktree the start answers %v", err)
	}
}
