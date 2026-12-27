package jobs

import (
	"context"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
)

type computerStandIn struct {
	*coretest.Devices
	mutex   sync.Mutex
	online  bool
	system  string
	refusal error
	woken   []string
}

func (c *computerStandIn) Find(_ context.Context, deviceID string) (core.Device, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if deviceID != "node-1" {
		return core.Device{}, core.ErrNotFound
	}
	return core.Device{ID: deviceID, Name: "desk.example.ts.net", OS: c.system, Online: c.online}, nil
}

func (c *computerStandIn) WakeForCommand(ctx context.Context, deviceID string) error {
	return c.WakeForPrompt(ctx, deviceID)
}

func (c *computerStandIn) WakeForPrompt(ctx context.Context, deviceID string) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.refusal != nil {
		return c.refusal
	}
	caller, _ := identity.FromContext(ctx)
	c.woken = append(c.woken, deviceID+" for "+caller.Login)
	return nil
}

func (h *harness) computerIs(online, linked bool) {
	h.t.Helper()
	h.agents.set(func() { h.agents.away = !linked })
	h.computer.mutex.Lock()
	defer h.computer.mutex.Unlock()
	h.computer.online = online
}

func (h *harness) refuseWakes(err error) {
	h.t.Helper()
	h.computer.mutex.Lock()
	defer h.computer.mutex.Unlock()
	h.computer.refusal = err
}

func (h *harness) wantWoken(times int) {
	h.t.Helper()
	h.computer.mutex.Lock()
	defer h.computer.mutex.Unlock()
	if want := slices.Repeat([]string{"node-1 for me@example.com"}, times); !slices.Equal(h.computer.woken, want) {
		h.t.Fatalf("woke %q, want %q", h.computer.woken, want)
	}
}

func wakingPrompt(changes map[string]any) map[string]any {
	agent := newPrompt(changes)
	agent["wake"] = true
	return agent
}

func TestAPromptWakesItsComputerAndGoesOut(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		hub.computerIs(false, false)
		job := hub.create(onceAt("2026-07-01T21:00:00Z", wakingPrompt(nil)))
		hub.sleepUntil("2026-07-01T20:59:59Z")
		hub.wantWoken(0)
		hub.sleepUntil("2026-07-01T21:00:01Z")
		hub.wantWoken(1)
		hub.wantRun(job.ID, "running", "the computer is waking up")
		hub.computerIs(true, false)
		hub.sleep(20 * time.Second)
		hub.wantRun(job.ID, "running", "the computer is on, but tsynapse is not connected there")
		hub.computerIs(true, true)
		hub.sleep(20 * time.Second)
		hub.wantSent("check the logs")
		hub.agents.finish()
		hub.sleep(time.Minute)
		if run := hub.wantRun(job.ID, "succeeded", ""); run.WokenAt == nil || !run.WokenAt.Equal(run.StartedAt) {
			t.Fatalf("the run does not say that the computer was woken: %+v", run)
		}
		hub.wantWoken(1)
	})
}

func TestAComputerThatDoesNotComeIsWokenOnce(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		hub.computerIs(false, false)
		job := hub.create(onceAt("2026-07-01T21:00:00Z", wakingPrompt(map[string]any{"waitHours": 1})))
		hub.sleepUntil("2026-07-01T21:02:00Z")
		hub.restart(10 * time.Second)
		hub.wantRun(job.ID, "running", "the computer is waking up")
		hub.sleepUntil("2026-07-01T21:03:20Z")
		hub.wantRun(job.ID, "running", didNotCome)
		hub.sleepUntil("2026-07-01T22:01:00Z")
		hub.wantRun(job.ID, "skipped", didNotCome)
		hub.wantPushes("claude in app: The prompt was not sent, because the computer is not connected, although the hub tried to wake it")
		hub.wantWoken(1)
	})
}

func TestEachRunWakesTheComputerAgain(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		hub.computerIs(false, false)
		job := hub.create(often("0 21 * * *", wakingPrompt(map[string]any{"whenAway": "skip"}), nil))
		hub.sleepUntil("2026-07-01T21:06:00Z")
		hub.wantRun(job.ID, "skipped", didNotCome)
		hub.wantWoken(1)
		hub.sleepUntil("2026-07-02T21:00:01Z")
		hub.wantWoken(2)
	})
}

func TestNothingIsWokenThatShouldNotBe(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		hub.computerIs(false, false)
		sleeps := hub.create(onceAt("2026-07-01T21:00:00Z", newPrompt(nil)))
		off := hub.create(often("0 21 * * *", wakingPrompt(nil), nil))
		deleted := hub.create(often("0 21 * * *", wakingPrompt(nil), nil))
		hub.change(off.ID, map[string]any{"enabled": false})
		hub.remove(deleted.ID)
		hub.sleepUntil("2026-07-01T21:10:00Z")
		hub.wantRun(sleeps.ID, "running", "the computer is not connected")

		hub.computerIs(true, false)
		on := hub.create(onceAt("2026-07-01T21:30:00Z", wakingPrompt(nil)))
		hub.sleepUntil("2026-07-01T21:40:00Z")
		hub.wantRun(on.ID, "running", "the computer is not connected")

		hub.agents.set(func() { hub.agents.away, hub.agents.busy = false, true })
		hub.create(onceAt("2026-07-01T22:00:00Z", wakingPrompt(nil)))
		hub.sleepUntil("2026-07-01T22:10:00Z")
		hub.wantWoken(0)
	})
}

func TestARunSaysWhyItsComputerIsNotWoken(t *testing.T) {
	onPrompts(t, func(hub *harness) {
		hub.computerIs(false, false)
		hub.refuseWakes(huma.Error403Forbidden("wake-on-LAN is turned off in the settings"))
		job := hub.create(onceAt("2026-07-01T21:00:00Z", wakingPrompt(nil)))
		hub.sleepUntil("2026-07-01T21:10:00Z")
		if run := hub.wantRun(job.ID, "running", "the computer is not connected, and wake-on-LAN is turned off in the settings"); run.WokenAt != nil {
			t.Fatalf("the run says that the computer was woken: %+v", run)
		}
		hub.refuseWakes(errNoWay)
		hub.sleep(time.Minute)
		hub.wantRun(job.ID, "running", "the computer is not connected")
		hub.refuseWakes(nil)
		hub.sleep(time.Minute)
		hub.wantRun(job.ID, "running", "the computer is waking up")
		hub.wantWoken(1)
	})
}
