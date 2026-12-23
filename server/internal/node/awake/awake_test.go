package awake

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

type fakeHold struct {
	ended    atomic.Bool
	released atomic.Bool
}

func (h *fakeHold) Ended() bool { return h.ended.Load() }
func (h *fakeHold) Release()    { h.released.Store(true) }

type desk struct {
	mutex     sync.Mutex
	reason    string
	level     int
	onBattery bool
	unknown   error
	refused   error
	holds     []*fakeHold
	log       bytes.Buffer
}

func (d *desk) change(change func()) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	change()
}

func (d *desk) Busy() string {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	return d.reason
}

func (d *desk) power(context.Context) (int, bool, error) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	return d.level, d.onBattery, d.unknown
}

func (d *desk) take() (Hold, error) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if d.refused != nil {
		return nil, d.refused
	}
	hold := &fakeHold{}
	d.holds = append(d.holds, hold)
	return hold, nil
}

func (d *desk) taken() []*fakeHold {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	return slices.Clone(d.holds)
}

func (d *desk) isAwake() bool {
	taken := d.taken()
	return len(taken) > 0 && !taken[len(taken)-1].released.Load()
}

func atDesk(t *testing.T, desk *desk, use func()) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		keeper := New([]Work{idleWork{}, desk}, desk.power, slog.New(slog.NewTextHandler(&desk.log, nil)))
		keeper.take = desk.take
		ctx, stop := context.WithCancel(t.Context())
		ended := make(chan struct{})
		go func() {
			defer close(ended)
			keeper.Run(ctx)
		}()
		time.Sleep(time.Second)
		use()
		stop()
		<-ended
		if desk.isAwake() {
			t.Fatal("the computer is kept awake after the end")
		}
	})
}

type idleWork struct{}

func (idleWork) Busy() string { return "" }

func pass(duration time.Duration) {
	time.Sleep(duration)
	synctest.Wait()
}

func TestAComputerIsAwakeWhileItWorksAndAMinuteLonger(t *testing.T) {
	desk := &desk{}
	atDesk(t, desk, func() {
		pass(time.Hour)
		if desk.isAwake() {
			t.Fatal("an idle computer is kept awake")
		}
		desk.change(func() { desk.reason = "an agent works" })
		pass(lookInterval)
		if !desk.isAwake() {
			t.Fatal("a busy computer may sleep")
		}
		pass(8 * time.Hour)
		desk.change(func() { desk.reason = "" })
		pass(lingering - 2*lookInterval)
		desk.change(func() { desk.reason = "a terminal is in use" })
		pass(lookInterval)
		if len(desk.taken()) != 1 || !desk.isAwake() {
			t.Fatalf("a short gap ended the hold, %d holds", len(desk.taken()))
		}
		desk.change(func() { desk.reason = "" })
		pass(lingering + lookInterval)
		if desk.isAwake() {
			t.Fatal("the computer is still kept awake")
		}
	})
	if !strings.Contains(desk.log.String(), "an agent works") {
		t.Fatalf("the log does not say why: %s", desk.log.String())
	}
}

func TestABatteryIsNotEmptied(t *testing.T) {
	desk := &desk{reason: "an agent works", level: leastLevel + 1, onBattery: true}
	atDesk(t, desk, func() {
		if !desk.isAwake() {
			t.Fatal("a battery with enough power was not used")
		}
		desk.change(func() { desk.level = leastLevel })
		pass(powerInterval + lookInterval)
		if desk.isAwake() {
			t.Fatal("the last power of the battery is used")
		}
		desk.change(func() { desk.onBattery = false })
		pass(powerInterval + lookInterval)
		if !desk.isAwake() {
			t.Fatal("a computer on mains power may sleep")
		}
		desk.change(func() { desk.unknown = errors.New("the battery does not answer") })
		pass(powerInterval + lookInterval)
		if desk.isAwake() {
			t.Fatal("a computer whose power is not known is kept awake")
		}
	})
}

func TestAComputerWithoutABatteryStaysAwake(t *testing.T) {
	desk := &desk{reason: "an agent works", level: 0, onBattery: false}
	atDesk(t, desk, func() {
		pass(time.Hour)
		if !desk.isAwake() {
			t.Fatal("the missing battery counts as an empty one")
		}
	})
}

func TestAHoldThatEndedByItselfIsTakenAgain(t *testing.T) {
	desk := &desk{reason: "an agent works"}
	atDesk(t, desk, func() {
		desk.taken()[0].ended.Store(true)
		pass(lookInterval)
		if len(desk.taken()) != 2 || !desk.isAwake() {
			t.Fatalf("%d holds were taken, want 2", len(desk.taken()))
		}
	})
}

func TestARefusalIsToldOnce(t *testing.T) {
	desk := &desk{reason: "an agent works", refused: errors.New("no such program")}
	atDesk(t, desk, func() {
		pass(time.Hour)
		desk.change(func() { desk.refused = nil })
		pass(lookInterval)
		if !desk.isAwake() {
			t.Fatal("the computer was not kept awake after the refusal ended")
		}
	})
	if told := strings.Count(desk.log.String(), "no such program"); told != 1 {
		t.Fatalf("the refusal is in the log %d times", told)
	}
}
