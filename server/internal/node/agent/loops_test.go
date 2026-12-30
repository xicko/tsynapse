//go:build darwin || linux

package agent

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func timer(id string, isRecurring bool, next time.Duration) string {
	return fmt.Sprintf(`timer {"id":%q,"schedule":"5 * * * *","recurring":%t,"loop":%t,"prompt":"say again","next_fire_at":%d}`, id, isRecurring, !isRecurring, time.Now().Add(next).UnixMilli())
}

func tellsLoops(ids ...string) func(nodelink.AgentEvent) bool {
	return func(event nodelink.AgentEvent) bool {
		if event.Loops == nil || len(event.Loops.Items) != len(ids) {
			return false
		}
		for index, loop := range event.Loops.Items {
			if loop.ID != ids[index] {
				return false
			}
		}
		return true
	}
}

func timesTold(events []nodelink.AgentEvent) int {
	told := 0
	for _, event := range events {
		if event.Loops != nil {
			told++
		}
	}
	return told
}

func TestAnAgentStaysWhileItsLoopComesBackSoon(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		next  time.Duration
		stays bool
	}{"within the hour": {50 * time.Minute, true}, "in a few hours": {5 * time.Hour, false}, "never came": {-time.Hour, false}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			id := b.start(b.request(claudeName, b.computer.Folder("app"), timer("a", true, test.next)+"\nsay set"))
			b.waitFor(id, "the loop is told", tellsLoops("a"))
			b.waitForState(id, stateIdle)
			running := b.executor.find(id)
			running.closeIdle()
			if stays := running.context.Err() == nil; stays != test.stays {
				t.Fatalf("the process stays: %t, want %t", stays, test.stays)
			}
		})
	}
}

func TestARoundThatBeginsMovesItsLoop(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request(claudeName, b.computer.Folder("app"), timer("hourly", true, 30*time.Second)+"\n"+timer("own", false, time.Minute)+"\nsay set"))
	b.waitFor(id, "the loops are told", tellsLoops("hourly", "own"))
	b.waitForState(id, stateIdle)
	running := b.executor.find(id)
	running.beginsRound(time.Now())
	b.waitFor(id, "the next round is an hour later", func(event nodelink.AgentEvent) bool {
		return tellsLoops("hourly", "own")(event) && time.Until(event.Loops.Items[0].NextAt) > 50*time.Minute
	})
	running.beginsRound(time.Now())
	b.waitFor(id, "a round that sets its own time runs until it sets the next", func(event nodelink.AgentEvent) bool {
		return tellsLoops("hourly", "own")(event) && event.Loops.Items[1].Runs
	})
	before := timesTold(b.hub.received(id))
	running.beginsRound(time.Now())
	if after := timesTold(b.hub.received(id)); after != before {
		t.Fatalf("a round that is not due told the loops %d times", after-before)
	}
}

func TestAnAgentWithoutLoopsSaysSoOnce(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	id := b.start(b.request(claudeName, b.computer.Folder("app"), "say one"))
	b.waitFor(id, "no loop is told", tellsLoops())
	b.waitForRests(id, 1)
	b.say(id, "say two")
	b.waitForRests(id, 2)
	if told := timesTold(b.hub.received(id)); told != 1 {
		t.Fatalf("that there is no loop was told %d times", told)
	}
}

func TestAGoalLeavesTheLoopOfItsSession(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	id := b.start(b.request(claudeName, folder, timer("a", true, 50*time.Minute)+"\nsay set"))
	b.waitFor(id, "the loop is told", tellsLoops("a"))
	b.waitForRests(id, 1)
	b.say(id, "/goal reach 3")
	b.waitFor(id, "the last step", func(event nodelink.AgentEvent) bool { return strings.HasPrefix(event.Text, "step 3 ") })
	b.waitForRests(id, 2)
	running := b.executor.find(id)
	running.closeIdle()
	if running.context.Err() != nil {
		t.Fatal("the process ended, although the loop comes back soon")
	}
	if told := timesTold(b.hub.received(id)); told != 1 {
		t.Fatalf("the loop was told %d times", told)
	}

	b.say(id, "/goal reach 100000")
	b.waitFor(id, "a step of the second goal", func(event nodelink.AgentEvent) bool { return strings.HasPrefix(event.Text, "step 5 ") })
	b.stopTurn(id)
	wish := b.wishToRewind(claudeName, folder, id, 1)
	wish.Do = true
	if done := b.rewind(wish); !done.Done || b.pursues(claudeName, wish) {
		t.Fatalf("going back to before the goal gives %+v", done)
	}
}

func (b *bench) stopLoop(id, loopID string) {
	b.t.Helper()
	request := nodelink.AgentStopLoops{SessionID: id, Run: 1, Items: []nodelink.AgentLoop{{ID: loopID, Prompt: "say again", PacesItself: true}}}
	if err := b.call(nodelink.MethodAgentStopLoops, request, nil); err != nil {
		b.t.Fatal(err)
	}
}

func TestARoundOfAStoppedLoopNeverReachesTheAgent(t *testing.T) {
	t.Parallel()
	for name, isStopped := range map[string]bool{"a loop that goes on": false, "a stopped loop": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			folder := b.computer.Folder("app")
			id := b.start(b.request(claudeName, folder, timer("own", false, time.Minute)+"\nfires say again\nsay set"))
			b.waitForRests(id, 1)
			before := len(b.hub.received(id))
			if isStopped {
				b.stopLoop(id, "own")
				b.waitFor(id, "the loop is marked", func(event nodelink.AgentEvent) bool { return tellsLoops("own")(event) && event.Loops.Items[0].Stopped })
			}
			agenttest.FinishBackground(t, folder)
			if !isStopped {
				b.waitFor(id, "the round answers", func(event nodelink.AgentEvent) bool { return event.Text == "again" })
				b.waitForRests(id, 2)
				return
			}
			b.waitFor(id, "the round is over", tellsLoops())
			b.say(id, "say hello")
			b.waitForText(id, "hello")
			b.waitForRests(id, 2)
			var texts []string
			for _, event := range b.hub.received(id)[before:] {
				if event.Text != "" {
					texts = append(texts, event.Text)
				}
			}
			if !slices.Equal(texts, []string{"say hello", "hello"}) {
				t.Fatalf("the timeline shows %q", texts)
			}
			b.say(id, "say again")
			b.waitFor(id, "the owner can say the same", func(event nodelink.AgentEvent) bool { return event.Text == "again" })
		})
	}
}

func TestAnAgentKnowsTheLoopsThatWereStoppedBeforeItStarted(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	request := b.request(claudeName, b.computer.Folder("app"), timer("a", true, time.Hour)+"\nrecall")
	request.StoppedLoops = []nodelink.AgentLoop{{ID: "a", Prompt: "say again", Schedule: "5 * * * *", EverySeconds: 3600}}
	id := b.start(request)
	b.waitFor(id, "the loop stays stopped", func(event nodelink.AgentEvent) bool { return tellsLoops("a")(event) && event.Loops.Items[0].Stopped })
	b.waitForState(id, stateIdle)
	if answer := said(b.hub.received(id), "message"); !strings.Contains(answer, "a (say again)") || !strings.Contains(answer, "CronDelete") {
		t.Fatalf("the agent %s", answer)
	}
	running := b.executor.find(id)
	running.closeIdle()
	if running.context.Err() == nil {
		t.Fatal("the process stays for a stopped loop")
	}
}
