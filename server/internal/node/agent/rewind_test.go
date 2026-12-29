//go:build darwin || linux

package agent

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (b *bench) rewind(asked nodelink.AgentRewindAsk) nodelink.AgentRewound {
	b.t.Helper()
	var answer nodelink.AgentRewound
	if err := b.call(nodelink.MethodAgentRewind, asked, &answer); err != nil {
		b.t.Fatal(err)
	}
	return answer
}

func (b *bench) wishToRewind(provider, folder, sessionID string, count int) nodelink.AgentRewindAsk {
	b.t.Helper()
	asked := nodelink.AgentRewindAsk{SessionID: sessionID, Provider: provider, Directory: folder}
	for _, event := range b.hub.received(sessionID) {
		if event.ResumeToken != "" {
			asked.Conversation = event.ResumeToken
		}
		if event.Said != nil {
			asked.Messages = append([]string{event.Said.ID}, asked.Messages...)
		}
	}
	if len(asked.Messages) < count || asked.Conversation == "" {
		b.t.Fatalf("the hub knows %+v", asked)
	}
	asked.Messages = asked.Messages[:count]
	return asked
}

func (b *bench) restarted(id, provider, folder string, rewound bool) string {
	b.t.Helper()
	before := b.hub.received(id)
	next := b.request(provider, folder, "recall")
	next.SessionID, next.Run, next.LastEvent, next.Rewound = id, 2, int64(len(before)), rewound
	next.ResumeToken = b.wishToRewind(provider, folder, id, 1).Conversation
	b.start(next)
	var after []nodelink.AgentEvent
	until.True(b.t, "the agent answers", func() bool {
		after = b.hub.received(id)[len(before):]
		return slices.ContainsFunc(after, func(event nodelink.AgentEvent) bool { return event.State == stateIdle })
	})
	return said(after, "message")
}

func TestAConversationGoesBackToBeforeAMessage(t *testing.T) {
	t.Parallel()
	for _, provider := range []string{claudeName, codexName} {
		t.Run(provider, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			folder := b.computer.Folder("app")
			id, _ := b.twoAnswers(provider, folder)
			b.say(id, "say cherry")
			b.answersOf(id, 3)
			b.waitForRests(id, 3)

			wish := b.wishToRewind(provider, folder, id, 2)
			if look := b.rewind(wish); look != (nodelink.AgentRewound{}) {
				t.Fatalf("the look gives %+v", look)
			}
			if b.executor.find(id) == nil {
				t.Fatal("the look ended the program")
			}
			wish.Do = true
			for range 2 {
				if done := b.rewind(wish); done != (nodelink.AgentRewound{Done: true, Removed: 2}) {
					t.Fatalf("going back gives %+v", done)
				}
			}
			answer := b.restarted(id, provider, folder, true)
			if !strings.Contains(answer, "say apple | apple") || strings.Contains(answer, "banana") || strings.Contains(answer, "cherry") || !strings.Contains(answer, rewoundPreface) {
				t.Fatalf("the agent %s", answer)
			}
		})
	}
}

func TestAConversationGoesBackToItsBeginning(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for _, provider := range []string{claudeName, codexName} {
		folder := b.computer.Folder(provider)
		id, _ := b.twoAnswers(provider, folder)
		b.waitForRests(id, 2)
		wish := b.wishToRewind(provider, folder, id, 2)
		wish.Do = true
		if done := b.rewind(wish); !done.Done {
			t.Fatalf("%s: going back gives %+v", provider, done)
		}
		if answer := b.restarted(id, provider, folder, true); strings.Contains(answer, "apple") {
			t.Fatalf("%s: the agent %s", provider, answer)
		}
	}
}

func TestOnlyAMessageThatBeganATurnBegins(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for _, provider := range []string{claudeName, codexName} {
		id := b.start(b.request(provider, b.computer.Folder(provider), "say apple\nhang"))
		b.waitFor(id, "a message", func(event nodelink.AgentEvent) bool { return event.Kind == "message" })
		b.say(id, "say steered")
		var begins []bool
		for _, event := range b.waitFor(id, "the second message", func(event nodelink.AgentEvent) bool { return event.Text == "say steered" }) {
			if event.Said != nil {
				begins = append(begins, event.Said.Begins)
			}
		}
		if !slices.Equal(begins, []bool{true, false}) {
			t.Errorf("%s: the messages begin %v", provider, begins)
		}
	}
}

func TestTheFilesGoBackWithTheConversation(t *testing.T) {
	t.Parallel()
	for _, provider := range []string{claudeName, codexName} {
		t.Run(provider, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			folder := b.computer.Repository("app", map[string]string{"a.txt": "one\n", "b.txt": "one\n"})
			request := b.request(provider, folder, "run echo two >> a.txt")
			place, id := b.apart(request).Directory, request.SessionID
			b.turnsEnd(id, 1)
			b.say(id, "run echo three >> a.txt")
			b.turnsEnd(id, 2)
			b.say(id, "run echo four >> a.txt && echo new > c.txt")
			b.turnsEnd(id, 3)
			b.waitForRests(id, 3)
			agenttest.Write(t, filepath.Join(place, "b.txt"), "of the owner\n")

			wish := b.wishToRewind(provider, place, id, 2)
			wish.Files = &nodelink.AgentTakeBackAsk{SessionID: id}
			look := b.rewind(wish)
			if look.Done || look.Obstacle != "" || look.Files == nil || look.Files.Done || look.Files.Turn != 2 || !slices.Equal(namesOf(look.Files.Changes), []string{"change a.txt", "delete c.txt"}) {
				t.Fatalf("the look gives %+v, %+v", look, look.Files)
			}
			wish.Do = true
			agenttest.Write(t, filepath.Join(place, "c.txt"), "of the owner\n")
			wish.Files.State = look.Files.State
			moved := b.rewind(wish)
			if moved.Done || moved.Removed != 0 || moved.Files.State == look.Files.State {
				t.Fatalf("after a file changed the answer is %+v", moved)
			}
			wish.Files.State = moved.Files.State
			if done := b.rewind(wish); !done.Done || !done.Files.Done || done.Removed != 2 {
				t.Fatalf("going back gives %+v, %+v", done, done.Files)
			}
			b.expectText(filepath.Join(place, "a.txt"), "one\ntwo\n")
			b.expectText(filepath.Join(place, "b.txt"), "of the owner\n")
			b.expectText(filepath.Join(place, "c.txt"), "of the owner\n")
			turns := b.turnsOf(id).Turns
			if back := turns[len(turns)-1]; back.Number != 4 || back.TakesBack != 2 || back.TakesBackLast != 3 {
				t.Fatalf("the turns are %+v", turns)
			}
		})
	}
}

func TestWhatKeepsAConversationFromGoingBack(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	for _, provider := range []string{claudeName, codexName} {
		folder := b.computer.Folder(provider)
		id, _ := b.twoAnswers(provider, folder)
		b.waitForRests(id, 2)
		wish := b.wishToRewind(provider, folder, id, 1)

		gone := wish
		gone.Messages = []string{"01234567-0123-4123-8123-0123456789ab"}
		if look := b.rewind(gone); look.Obstacle != nodelink.RewindObstacleGone {
			t.Errorf("%s: a message that nobody knows gives %+v", provider, look)
		}
		bad := wish
		bad.Messages = []string{"../key"}
		if err := b.call(nodelink.MethodAgentRewind, bad, nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%s: a path instead of a message gives %v", provider, err)
		}
		b.say(id, "hang")
		b.waitFor(id, "the third message", func(event nodelink.AgentEvent) bool { return event.Text == "hang" })
		for _, does := range []bool{false, true} {
			wish.Do = does
			if busy := b.rewind(wish); busy != (nodelink.AgentRewound{Obstacle: nodelink.ObstacleAtWork}) {
				t.Errorf("%s: while the agent works the answer is %+v", provider, busy)
			}
		}
	}
}

func TestAShortenedConversationOfClaudeStaysWhole(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	id, _ := b.twoAnswers(claudeName, folder)
	b.waitForRests(id, 2)
	wish := b.wishToRewind(claudeName, folder, id, 2)
	agenttest.ShortenConversation(wish.Conversation)
	wish.Do = true
	if done := b.rewind(wish); done != (nodelink.AgentRewound{Obstacle: nodelink.RewindObstacleShortened}) {
		t.Fatalf("going back gives %+v", done)
	}
	if answer := b.restarted(id, claudeName, folder, false); !strings.Contains(answer, "banana") || strings.Contains(answer, rewoundPreface) {
		t.Fatalf("the agent %s", answer)
	}
}

func TestAConversationThatAnotherWindowHasOpenStays(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	id, _ := b.twoAnswers(claudeName, folder)
	b.waitForRests(id, 2)
	b.computer.OpenElsewhere(claudeName)
	wish := b.wishToRewind(claudeName, folder, id, 1)
	wish.Do = true
	if done := b.rewind(wish); done != (nodelink.AgentRewound{Obstacle: nodelink.RewindObstacleElsewhere}) {
		t.Fatalf("going back gives %+v", done)
	}
}

func TestAGoalGoesBackWithTheConversation(t *testing.T) {
	t.Parallel()
	for _, provider := range []string{claudeName, codexName} {
		t.Run(provider, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			folder := b.computer.Folder("app")
			id := b.start(b.request(provider, folder, "say apple"))
			b.waitForRests(id, 1)
			b.say(id, "/goal reach 100000")
			b.waitFor(id, "three steps", func(event nodelink.AgentEvent) bool { return strings.HasPrefix(event.Text, "step 3 ") })
			b.stopTurn(id)
			b.say(id, "say later")
			b.waitForText(id, "later")
			b.stopTurn(id)

			wish := b.wishToRewind(provider, folder, id, 1)
			wish.Do = true
			if done := b.rewind(wish); done != (nodelink.AgentRewound{Done: true, Removed: 1}) {
				t.Fatalf("going back to a message after the goal gives %+v", done)
			}
			if !b.pursues(provider, wish) {
				t.Fatal("the goal is gone, although it was set before the message")
			}
			wish.Messages = b.wishToRewind(provider, folder, id, 2).Messages
			if done := b.rewind(wish); !done.Done {
				t.Fatalf("going back to the goal gives %+v", done)
			}
			if b.pursues(provider, wish) {
				t.Fatal("the goal is still there")
			}
			if answer := b.restarted(id, provider, folder, true); !strings.Contains(answer, "apple") || strings.Contains(answer, "step") {
				t.Fatalf("the agent %s", answer)
			}
		})
	}
}

func (b *bench) stopTurn(id string) {
	b.t.Helper()
	seen := len(b.hub.received(id))
	if err := b.call(nodelink.MethodAgentInterrupt, nodelink.AgentInterrupt{SessionID: id, Run: 1}, nil); err != nil {
		b.t.Fatal(err)
	}
	until.True(b.t, "the turn stops", func() bool {
		return slices.ContainsFunc(b.hub.received(id)[seen:], func(event nodelink.AgentEvent) bool { return event.State == stateIdle })
	})
}

func (b *bench) pursues(provider string, wish nodelink.AgentRewindAsk) bool {
	b.t.Helper()
	return agenttest.PursuesGoal(provider, wish.Conversation)
}

func TestACommandThatBeginsNoTurnIsNoPlaceToGoBackTo(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]bool{"/goal": true, "/goal clear": true, "/goal Pause": true, "/compact": true, "/goal ship it": false, "/goal resume": false, "/goals": false} {
		if got := (prompt{text: text}).beginsNoTurn(); got != want {
			t.Errorf("%q begins no turn: %v", text, got)
		}
	}
}
