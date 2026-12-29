//go:build darwin || linux

package agent

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type unlooked struct {
	*bench
	id    string
	place string
}

func (u unlooked) isSlow() {
	u.executor.tracker.setPace(u.id, pace{finished: time.Now(), took: time.Hour})
}

func (u unlooked) isQuick() {
	u.executor.tracker.setPace(u.id, pace{})
}

func (u unlooked) ownerWrites() {
	agenttest.Write(u.t, filepath.Join(u.place, "a.txt"), "of the owner\n")
	agenttest.Write(u.t, filepath.Join(u.place, "own.txt"), "of the owner\n")
}

func (u unlooked) works(file string) {
	u.t.Helper()
	u.say(u.id, "run echo new > "+file+"\nsay wrote "+file+"\nawait")
	u.waitForMessage(u.id, "wrote "+file)
}

func (u unlooked) rests(turns int) nodelink.AgentTurn {
	u.t.Helper()
	u.say(u.id, "say over")
	return u.turnsEnd(u.id, turns)[turns-1]
}

func TestFilesOfTheOwnerStayWhereATurnWasNotLookedAt(t *testing.T) {
	t.Parallel()
	for name, scene := range map[string]struct {
		messages int
		play     func(u unlooked)
	}{
		"at its beginning": {messages: 2, play: func(u unlooked) {
			u.isSlow()
			u.ownerWrites()
			u.works("b.txt")
			u.isQuick()
			u.rests(2)
		}},
		"at its end": {messages: 2, play: func(u unlooked) {
			u.works("b.txt")
			u.isSlow()
			u.rests(2)
			u.ownerWrites()
		}},
		"between two that are shown together": {messages: 4, play: func(u unlooked) {
			u.works("b.txt")
			u.isSlow()
			u.rests(2)
			u.ownerWrites()
			u.works("c.txt")
			u.isQuick()
			if joined := u.rests(2); joined.Last != 3 {
				u.t.Fatalf("the turn is %+v", joined)
			}
		}},
		"in the middle of the way back": {messages: 4, play: func(u unlooked) {
			u.works("b.txt")
			u.isSlow()
			u.rests(2)
			u.ownerWrites()
			u.isQuick()
			u.works("c.txt")
			u.rests(3)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			request := b.request(claudeName, b.computer.Repository("app", map[string]string{"a.txt": "one\n"}), "run echo two >> a.txt")
			u := unlooked{bench: b, place: b.apart(request).Directory, id: request.SessionID}
			b.turnsEnd(u.id, 1)
			scene.play(u)

			if name != "in the middle of the way back" {
				for _, state := range []string{"", b.takeBack(u.id, "").State} {
					if answer := b.takeBack(u.id, state); answer.Done || answer.Obstacle != nodelink.ObstacleNotLooked {
						t.Errorf("undoing the turn gives %+v", answer)
					}
				}
			}
			wish := b.wishToRewind(claudeName, u.place, u.id, scene.messages)
			wish.Files = &nodelink.AgentTakeBackAsk{SessionID: u.id}
			look := b.rewind(wish)
			if look.Obstacle != "" || look.Files == nil || look.Files.Obstacle != nodelink.ObstacleNotLooked {
				t.Errorf("the look gives %+v, %+v", look, look.Files)
			}
			wish.Do, wish.Files.State = true, look.Files.State
			if answer := b.rewind(wish); answer.Done || answer.Removed != 0 {
				t.Errorf("going back with the files gives %+v, %+v", answer, answer.Files)
			}
			b.expectText(filepath.Join(u.place, "a.txt"), "of the owner\n")
			b.expectText(filepath.Join(u.place, "own.txt"), "of the owner\n")
			b.expectText(filepath.Join(u.place, "b.txt"), "new\n")
			if name == "between two that are shown together" {
				within := b.wishToRewind(claudeName, u.place, u.id, 2)
				within.Files = &nodelink.AgentTakeBackAsk{SessionID: u.id}
				if look := b.rewind(within); look.Files == nil || look.Files.Obstacle != nodelink.ObstacleStateGone {
					t.Errorf("the look at a message inside a turn gives %+v, %+v", look, look.Files)
				}
			}
			wish.Files = nil
			if done := b.rewind(wish); !done.Done || done.Removed != scene.messages {
				t.Errorf("going back without the files gives %+v", done)
			}
		})
	}
}

func TestWhatTheOwnerWritesRightAfterATurnIsNotOfTheNextOne(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.request(claudeName, b.computer.Repository("app", map[string]string{"a.txt": "one\n"}), "run echo two >> a.txt")
	u := unlooked{bench: b, place: b.apart(request).Directory, id: request.SessionID}
	b.turnsEnd(u.id, 1)
	u.ownerWrites()
	u.works("b.txt")
	u.rests(2)
	if done := b.takeBack(u.id, b.takeBack(u.id, "").State); !done.Done {
		t.Fatalf("undoing the turn gives %+v", done)
	}
	b.expectText(filepath.Join(u.place, "a.txt"), "of the owner\n")
	b.expectText(filepath.Join(u.place, "own.txt"), "of the owner\n")
	if exists(t, filepath.Join(u.place, "b.txt")) {
		t.Fatal("a file of the turn stays")
	}
}

func TestALookThatCameLateIsNone(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.request(claudeName, b.computer.Repository("app", map[string]string{"a.txt": "one\n"}), "run echo two >> a.txt")
	place, id := b.apart(request).Directory, request.SessionID
	b.turnsEnd(id, 1)
	agenttest.Write(t, filepath.Join(place, "own.txt"), "of the owner\n")
	if err := b.executor.tracker.note(id, func(ctx context.Context, n *notes) {
		last := &n.Turns[len(n.Turns)-1]
		last.To = nil
		n.end(ctx, time.Now().Add(-time.Hour))
	}); err != nil {
		t.Fatal(err)
	}
	if answer := b.takeBack(id, ""); answer.Obstacle != nodelink.ObstacleNotLooked {
		t.Fatalf("undoing the turn gives %+v", answer)
	}
}
