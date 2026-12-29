//go:build darwin || linux

package agent

import (
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) patient(provider, folder, prompt string) nodelink.AgentStart {
	request := b.request(provider, folder, prompt)
	request.GoOn = true
	return request
}

func (b *bench) waitsUntil(sessionID, state string, after time.Duration) {
	b.t.Helper()
	isWait := func(event nodelink.AgentEvent) bool { return event.WaitsUntil != nil }
	events := b.waitFor(sessionID, "a wait for the usage limit", isWait)
	wait := events[slices.IndexFunc(events, isWait)]
	if off := time.Until(*wait.WaitsUntil) - after; wait.State != state || wait.Detail != limitDetail || off.Abs() > time.Minute {
		b.t.Fatalf("the wait is %+v until %s, want %s in %s", wait, wait.WaitsUntil, state, after)
	}
}

func inHours(hours int) string {
	return "limit " + strconv.Itoa(hours*3600)
}

func TestClaudeWaitsForTheUsageLimitItself(t *testing.T) {
	t.Parallel()
	for name, suffix := range map[string]string{"new": "", "old": " old"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			folder := b.computer.Folder("app")
			id := b.start(b.patient(claudeName, folder, inHours(3)+suffix+"\nsay done"))
			b.waitsUntil(id, stateWorking, 3*time.Hour)
			agenttest.Lift(t, folder)
			events := b.waitForState(id, stateIdle)
			waits, goesOn := 0, false
			for _, event := range events {
				if event.WaitsUntil != nil {
					waits++
				}
				goesOn = goesOn || waits > 0 && event.State == stateWorking && event.WaitsUntil == nil
			}
			if waits != 1 || !goesOn {
				t.Fatalf("the agent told of %d waits, and that it goes on = %t: %+v", waits, goesOn, events)
			}
		})
	}
}

func TestAnAgentRestsUntilTheUsageLimitIsReset(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct{ provider, script string }{
		"claude, far away":              {claudeName, inHours(30)},
		"claude, far away, old version": {claudeName, inHours(30) + " old"},
		"codex":                         {codexName, inHours(30)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			request := b.patient(test.provider, b.computer.Folder("app"), "say begun\n"+test.script+"\nsay never")
			id := b.start(request)
			b.waitsUntil(id, stateIdle, 30*time.Hour)
			events := b.waitForState(id, stateIdle)
			if slices.ContainsFunc(events, func(event nodelink.AgentEvent) bool { return event.State == stateFailed || event.Text == "never" }) {
				t.Fatalf("the agent failed or went on: %+v", events)
			}
		})
	}
}

func TestACommandThatLeavesTheWorkKeepsTheWait(t *testing.T) {
	t.Parallel()
	for _, provider := range names {
		t.Run(provider, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			reset := time.Now().Add(30 * time.Hour).Truncate(time.Second).UTC()
			first := b.patient(provider, b.computer.Folder("app"), "say begun")
			id := b.start(first)
			b.waitForState(id, stateIdle)
			first.Run, first.WaitsUntil, first.Prompt = 2, &reset, compactMessage
			first.ResumeToken, first.LastEvent = b.tokenOf(id), int64(len(b.hub.received(id)))
			b.start(first)
			for index, step := range []struct {
				text  string
				waits bool
			}{{"", true}, {"/goal", true}, {loopMessage, provider == codexName}, {"say on", false}, {"/goal", false}} {
				if step.text != "" {
					if err := b.call(nodelink.MethodAgentSend, nodelink.AgentSend{SessionID: id, Run: 2, Text: step.text}, nil); err != nil {
						t.Fatal(err)
					}
				}
				rested := b.restOf(id, 2, index+1)
				if step.waits != (rested.WaitsUntil != nil && rested.WaitsUntil.Equal(reset)) {
					t.Fatalf("after %q the agent rests with %+v", step.text, rested)
				}
			}
		})
	}
}

func (b *bench) tokenOf(sessionID string) string {
	b.t.Helper()
	token := ""
	b.waitFor(sessionID, "a token", func(event nodelink.AgentEvent) bool {
		token = event.ResumeToken
		return token != ""
	})
	return token
}

func (b *bench) restOf(sessionID string, run int64, number int) nodelink.AgentEvent {
	b.t.Helper()
	var rests []nodelink.AgentEvent
	b.waitFor(sessionID, "a rest", func(event nodelink.AgentEvent) bool {
		if event.Run == run && event.State == stateIdle {
			rests = append(rests, event)
		}
		return len(rests) == number
	})
	return rests[number-1]
}

func TestAnAgentThatMayNotGoOnFailsAtTheUsageLimit(t *testing.T) {
	t.Parallel()
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startBench(t, nil)
			id := b.start(b.request(name, b.computer.Folder("app"), inHours(3)))
			events := b.waitForState(id, stateFailed)
			if last := latest(events); last.Detail != "You've hit your session limit" || last.WaitsUntil != nil {
				t.Fatalf("the last event is %+v", last)
			}
		})
	}
}

func TestOnlyALimitWithAResetIsWaitedFor(t *testing.T) {
	t.Parallel()
	now := time.Now()
	for name, test := range map[string]struct {
		seconds int64
		known   bool
	}{
		"none":      {0, false},
		"next week": {now.Add(6 * 24 * time.Hour).Unix(), true},
		"next year": {now.Add(365 * 24 * time.Hour).Unix(), false},
		"just now":  {now.Add(-time.Minute).Unix(), true},
		"long ago":  {now.Add(-48 * time.Hour).Unix(), false},
	} {
		if _, known := resetAt(test.seconds); known != test.known {
			t.Errorf("%s: known = %t", name, known)
		}
	}
	free := codexLimit{Primary: &codexWindow{Used: 99, ResetsAt: now.Add(time.Hour).Unix()}}
	if _, known := free.reset(); known {
		t.Error("a window that is not used up is waited for")
	}
}
