//go:build darwin || linux

package agent

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/node/throttle"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func limited(change func(*Executor)) func(*Executor) {
	return func(executor *Executor) {
		executor.limit = newLimitKeeper(true, executor.logger)
		executor.limit.pause = executor.pauseSessions
		executor.limit.throttle = throttle.InTurns(executor.logger)
		executor.limit.idleTime = func(context.Context) (time.Duration, error) { return time.Hour, nil }
		if change != nil {
			change(executor)
		}
	}
}

func (b *bench) limit(percent *int) (told nodelink.AgentLimitState) {
	b.t.Helper()
	if err := b.call(nodelink.MethodAgentLimit, nodelink.AgentLimitChoice{Percent: percent}, &told); err != nil {
		b.t.Fatal(err)
	}
	return told
}

func TestTheLimitComesFromTheHubAndHoldsAfterARestart(t *testing.T) {
	t.Parallel()
	b := newBench(t, agenttest.Install(t), limited(nil))
	if told := b.load().Limit; told == nil || told.Percent != 100 || !told.Automatic || !told.Approximate {
		t.Fatalf("without a choice the limit is %+v", told)
	}
	b.hub.limit = &nodelink.AgentLimitChoice{Percent: new(40)}
	b.link()
	until.True(t, "the limit of the hub holds", func() bool {
		told := b.load().Limit
		return told.Percent == 40 && !told.Automatic
	})
	b.unlink()
	b.executor.Close()
	again := newBench(t, b.computer, limited(nil))
	if told := again.load().Limit; told.Percent != 40 {
		t.Fatalf("after a restart without the hub the limit is %+v", told)
	}
	if told := again.limit(new(250)); told.Percent != 100 || told.Automatic {
		t.Fatalf("a limit beyond the whole computer became %+v", told)
	}
}

func TestAgentsGoOnWhenTheFirstAnswerOfTheHubIsMissing(t *testing.T) {
	t.Parallel()
	b := newBench(t, agenttest.Install(t), limited(nil))
	b.limit(new(throttle.Paused))
	b.hub.limit, b.hub.noLimit = &nodelink.AgentLimitChoice{}, 1
	b.link()
	until.True(t, "the pause ends although the hub failed once", func() bool { return b.load().Limit.Percent == throttle.Unlimited })
}

func TestAgentsGoOnWhenTheComputerDidNotHearOfIt(t *testing.T) {
	t.Parallel()
	b := newBench(t, agenttest.Install(t), limited(func(executor *Executor) { executor.limit.askAgain = 20 * time.Millisecond }))
	b.hub.limit = &nodelink.AgentLimitChoice{Percent: new(throttle.Paused)}
	b.link()
	until.True(t, "the pause of the hub holds", func() bool { return b.load().Limit.Percent == throttle.Paused })
	b.hub.set(func() { b.hub.limit = &nodelink.AgentLimitChoice{} })
	until.True(t, "the pause ends without a word of the hub", func() bool { return b.load().Limit.Percent == throttle.Unlimited })
}

func TestAnOwnerAtTheComputerGetsRoom(t *testing.T) {
	t.Parallel()
	unused := time.Minute
	b := newBench(t, agenttest.Install(t), limited(func(executor *Executor) {
		executor.limit.idleTime = func(context.Context) (time.Duration, error) { return unused, nil }
	}))
	if told := b.load().Limit; told.Percent != besideTheOwner || !told.Automatic || !told.InUse {
		t.Fatalf("beside an owner the limit is %+v", told)
	}
	if told := b.limit(new(100)); told.Percent != 100 || told.Automatic || told.InUse {
		t.Fatalf("the choice of the owner became %+v", told)
	}
	if told := b.limit(nil); told.Percent != besideTheOwner {
		t.Fatalf("back to automatic the limit is %+v", told)
	}
	unused = time.Hour
	b.executor.limit.lookedAt = time.Time{}
	if told := b.load().Limit; told.Percent != 100 || told.InUse {
		t.Fatalf("after the owner left the limit is %+v", told)
	}
}

func standsStill(told syscall.WaitStatus) bool {
	const stopped = 0x7f
	return uint32(told)&0xff == stopped
}

func (b *bench) waitUntilItStandsStill(sessionID string) {
	b.t.Helper()
	running := b.executor.find(sessionID)
	running.mutex.Lock()
	id := running.process.command.Process.Pid
	running.mutex.Unlock()
	until.True(b.t, "every thread of the agent stands still", func() bool {
		var told syscall.WaitStatus
		changed, err := syscall.Wait4(id, &told, syscall.WUNTRACED|syscall.WNOHANG, nil)
		return err == nil && changed == id && standsStill(told)
	})
}

func TestAPausedAgentGoesOnWhereItWas(t *testing.T) {
	t.Parallel()
	const idle = 3 * time.Second
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, limited(func(executor *Executor) { executor.timing.idle = idle }))
			folder := b.computer.Folder("app")
			working := b.start(b.request(name, folder, "children\nrun while [ ! -e "+filepath.Join(folder, "go")+" ]; do :; done\nsay finished"))
			agenttest.Children(t, folder)
			resting := b.start(b.request(name, b.computer.Folder("calm"), "say done"))
			b.waitForState(resting, stateIdle)
			if told := b.limit(new(0)); told.Percent != 0 {
				t.Fatalf("the limit is %+v", told)
			}
			if reason := b.executor.Busy(); reason != "" {
				t.Errorf("paused agents keep the computer awake: %s", reason)
			}
			b.waitUntilItStandsStill(resting)
			if err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: resting, Run: 1, Text: "say more"}, nil); err != nil {
				t.Fatal(err)
			}
			agenttest.Write(t, filepath.Join(folder, "go"), "")
			time.Sleep(idle + time.Second)
			for _, sessionID := range []string{resting, working} {
				if b.executor.find(sessionID) == nil {
					t.Fatalf("session %s ended during the pause", sessionID)
				}
				for _, line := range outline(b.hub.received(sessionID)) {
					if line == "message more" || line == "message finished" {
						t.Fatalf("a paused agent said %q", line)
					}
				}
			}
			b.limit(new(100))
			said := func(words string) func(nodelink.AgentEvent) bool {
				return func(event nodelink.AgentEvent) bool {
					return event.Kind == "message" && strings.Contains(event.Text, words)
				}
			}
			b.waitFor(resting, "the answer to the message of the pause", said("more"))
			b.waitFor(working, "the end of the turn", said("finished"))
		})
	}
}

func TestATurnThatLostItsConnectionInAPauseGoesOn(t *testing.T) {
	t.Parallel()
	b := startBench(t, limited(nil))
	folder := b.computer.Folder("app")
	mark := filepath.Join(folder, "go")
	sessionID := b.start(b.request(claudeName, folder, "run while [ ! -e "+mark+" ]; do sleep 0.05; done\nfail API Error: Connection error."))
	b.waitForState(sessionID, stateWorking)
	b.limit(new(0))
	agenttest.Write(t, mark, "")
	b.limit(new(100))
	events := b.waitForState(sessionID, stateFailed)
	if ended := latest(events); !ended.Interrupted {
		t.Fatalf("the hub does not hear that the turn may go on: %+v", ended)
	}
}

func TestATurnThatFailsBeforeTheEndOfAPauseIsNotedGoesOn(t *testing.T) {
	t.Parallel()
	failed := make(chan struct{})
	note := sync.OnceFunc(func() { close(failed) })
	b := startBench(t, limited(func(executor *Executor) {
		executor.limit.pause = func(paused bool) {
			if !paused {
				<-failed
			}
			executor.pauseSessions(paused)
		}
	}))
	defer note()
	folder := b.computer.Folder("app")
	mark := filepath.Join(folder, "go")
	sessionID := b.start(b.request(claudeName, folder, "run while [ ! -e "+mark+" ]; do sleep 0.05; done\nfail API Error: Connection error."))
	b.waitForState(sessionID, stateWorking)
	b.limit(new(0))
	agenttest.Write(t, mark, "")
	resumed := make(chan error, 1)
	go func() {
		resumed <- b.call(nodelink.MethodAgentLimit, nodelink.AgentLimitChoice{Percent: new(100)}, nil)
	}()
	ended := latest(b.waitForState(sessionID, stateFailed))
	note()
	if err := until.Received(t, resumed); err != nil {
		t.Fatal(err)
	}
	if !ended.Interrupted {
		t.Fatalf("the hub does not hear that the turn may go on: %+v", ended)
	}
}

func TestAnAgentStartedInAPauseWaits(t *testing.T) {
	t.Parallel()
	b := startBench(t, limited(nil))
	b.limit(new(0))
	sessionID := b.start(b.request(codexName, b.computer.Folder("app"), "say hello"))
	time.Sleep(time.Second)
	if lines := outline(b.hub.received(sessionID)); slices.Contains(lines, "message hello") {
		t.Fatalf("a paused agent did %v", lines)
	}
	if err := b.call(nodelink.MethodAgentStop, nodelink.AgentStop{SessionID: sessionID, Run: 1}, nil); err != nil {
		t.Fatal(err)
	}
	b.waitForState(sessionID, stateStopped)
}

func TestAWrongLimitIsRefused(t *testing.T) {
	t.Parallel()
	b := startBench(t, limited(nil))
	if _, err := b.executor.setLimit(t.Context(), json.RawMessage(`{"percent":"half"}`), nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Fatalf("setLimit() = %v", err)
	}
}
