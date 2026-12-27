package heavy

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/processes"
)

const (
	gibibyte   = 1 << 30
	processors = 16
)

type computer struct {
	t         *testing.T
	queue     *Queue
	now       time.Time
	busy      float64
	available int64
	problem   error
	measured  processes.Computer
	joined    []*waiter
}

type waiter struct {
	computer *computer
	turn     *Turn
	work     Work
	room     *room
}

func newComputer(t *testing.T, places int) *computer {
	t.Helper()
	c := &computer{t: t, now: time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC), available: 20 * gibibyte}
	c.queue = In(t.TempDir(), places)
	c.queue.now = func() time.Time { return c.now }
	c.queue.measure = func(context.Context) (processes.Computer, error) {
		c.measured.Processors = processors
		c.measured.Memory, c.measured.MemoryInUse = 24*gibibyte, 24*gibibyte-c.available
		return c.measured, c.problem
	}
	return c
}

func (c *computer) join(command string, alone bool) *waiter {
	c.t.Helper()
	work := Work{Command: command, Alone: alone, Queued: c.now}
	turn, err := c.queue.join(c.t.Context(), work)
	if err != nil {
		c.t.Fatal(err)
	}
	one := &waiter{computer: c, turn: turn, work: work, room: &room{read: c.queue.measure}}
	c.joined = append(c.joined, one)
	return one
}

func (c *computer) startFirst() *waiter {
	c.t.Helper()
	one := c.join("first", false)
	if !one.begins() {
		c.t.Fatal("with an empty queue the first one does not begin")
	}
	return one
}

func (w *waiter) look() (Line, bool) {
	w.computer.t.Helper()
	line, hasBegun, err := w.computer.queue.begin(w.computer.t.Context(), w.turn, w.work, w.room)
	if err != nil {
		w.computer.t.Fatal(err)
	}
	return line, hasBegun
}

func (w *waiter) begins() bool {
	w.computer.t.Helper()
	_, hasBegun := w.look()
	return hasBegun
}

func (w *waiter) beginsWithin(span time.Duration) (after time.Duration, hasBegun bool) {
	w.computer.t.Helper()
	const step = time.Second
	for ; after <= span; after += step {
		if w.begins() {
			return after, true
		}
		w.computer.pass(step)
	}
	return after, false
}

func (w *waiter) end() {
	w.computer.t.Helper()
	if err := w.turn.End(); err != nil {
		w.computer.t.Fatal(err)
	}
}

func (c *computer) pass(span time.Duration) {
	c.now = c.now.Add(span)
	busy := time.Duration(processors * c.busy * float64(span))
	c.measured.Busy += busy
	c.measured.Rested += processors*span - busy
}

func (c *computer) sleep(span time.Duration) { c.now = c.now.Add(span) }

func TestASecondCommandBeginsWhereThereIsRoom(t *testing.T) {
	t.Parallel()
	for name, one := range map[string]struct {
		places    int
		busy      float64
		available int64
		problem   error
		begins    bool
	}{
		"a quiet command":              {places: 2, busy: 0.36, available: 19 * gibibyte, begins: true},
		"half of the processors":       {places: 2, busy: 0.5, available: 12 * gibibyte, begins: true},
		"the processors are busy":      {places: 2, busy: 0.6, available: 19 * gibibyte},
		"not enough memory":            {places: 2, busy: 0.1, available: 12*gibibyte - 1},
		"nothing can be measured":      {places: 2, busy: 0.1, available: 19 * gibibyte, problem: errors.New("no")},
		"the usual one place":          {places: 1, busy: 0.1, available: 19 * gibibyte},
		"a setting that means nothing": {places: 0, busy: 0.1, available: 19 * gibibyte},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newComputer(t, one.places)
			c.busy, c.available, c.problem = one.busy, one.available, one.problem
			first, second := c.startFirst(), c.join("second", false)
			after, hasBegun := second.beginsWithin(5 * time.Minute)
			if hasBegun != one.begins || hasBegun && after != settling+watching {
				t.Fatalf("the second one began: %t after %s", hasBegun, after)
			}
			if hasBegun {
				return
			}
			first.end()
			if !second.begins() {
				t.Error("with nothing beside it the second one still waits")
			}
		})
	}
}

func TestRoomHasToLast(t *testing.T) {
	t.Parallel()
	c := newComputer(t, 2)
	c.startFirst()
	second := c.join("second", false)
	c.pass(settling)
	for range 10 {
		c.available = 20 * gibibyte
		if _, hasBegun := second.beginsWithin(watching - 2*time.Second); hasBegun {
			t.Fatal("it began although the memory was short a moment ago")
		}
		c.available = 5 * gibibyte
		if second.begins() {
			t.Fatal("it began without memory")
		}
	}
	c.available, c.busy = 20*gibibyte, 1
	if _, hasBegun := second.beginsWithin(time.Minute); hasBegun {
		t.Fatal("it began beside a command that takes every processor")
	}
	c.busy = 0
	if after, hasBegun := second.beginsWithin(time.Minute); !hasBegun || after > 2*watching {
		t.Fatalf("after the processors rest it began: %t after %s", hasBegun, after)
	}
}

func TestTheSleepOfTheComputerIsNoTimeOfACommand(t *testing.T) {
	t.Parallel()
	for name, one := range map[string]struct {
		places    int
		available int64
		alone     bool
	}{
		"one place":                     {places: 1, available: 20 * gibibyte},
		"not enough memory":             {places: 2, available: gibibyte},
		"a command that is there alone": {places: 2, available: 20 * gibibyte, alone: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newComputer(t, one.places)
			c.available = one.available
			if !c.join("first", one.alone).begins() {
				t.Fatal("with an empty queue the first one does not begin")
			}
			second := c.join("second", false)
			c.pass(5 * time.Second)
			c.sleep(8 * time.Hour)
			if after, hasBegun := second.beginsWithin(longestAhead - time.Minute); hasBegun {
				t.Fatalf("the second one began %s after the sleep", after)
			}
			if _, hasBegun := second.beginsWithin(2 * time.Minute); !hasBegun {
				t.Error("a command that never ends holds the queue")
			}
		})
	}
}

func TestTheSleepOfTheComputerShowsNoRoom(t *testing.T) {
	t.Parallel()
	c := newComputer(t, 2)
	c.startFirst()
	second := c.join("second", false)
	c.pass(5 * time.Second)
	c.sleep(time.Minute)
	const untilHalfWatched = settling + watching/2 - 5*time.Second
	if after, hasBegun := second.beginsWithin(untilHalfWatched); hasBegun {
		t.Fatalf("it began %s after the first sleep", after)
	}
	c.sleep(time.Minute)
	if after, hasBegun := second.beginsWithin(time.Minute); !hasBegun || after != watching/2-time.Second {
		t.Errorf("after the second sleep it began: %t after %s", hasBegun, after)
	}
}

func TestACommandThatJustBeganIsCounted(t *testing.T) {
	t.Parallel()
	c := newComputer(t, 3)
	c.startFirst()
	second, third, fourth := c.join("second", false), c.join("third", false), c.join("fourth", false)
	if _, hasBegun := second.beginsWithin(time.Minute); !hasBegun {
		t.Fatal("the second one does not begin")
	}
	if after, hasBegun := third.beginsWithin(time.Minute); !hasBegun || after != settling+watching {
		t.Errorf("the third one began: %t after %s", hasBegun, after)
	}
	if _, hasBegun := fourth.beginsWithin(5 * time.Minute); hasBegun {
		t.Error("a fourth one began in three places")
	}
}

func TestNobodyOvertakes(t *testing.T) {
	t.Parallel()
	c := newComputer(t, 2)
	c.startFirst()
	second, third := c.join("second", false), c.join("third", false)
	c.pass(time.Minute)
	for range 60 {
		line, hasBegun := third.look()
		if hasBegun || len(line.Running) != 1 || len(line.Before) != 1 || line.Before[0].Command != "second" {
			t.Fatalf("the third one began: %t, and sees %+v", hasBegun, line)
		}
		c.pass(time.Second)
	}
	if _, hasBegun := second.beginsWithin(time.Minute); !hasBegun {
		t.Error("the second one does not begin")
	}
}

func TestACommandAloneHasTheComputerForItself(t *testing.T) {
	t.Parallel()
	c := newComputer(t, 2)
	first, before := c.startFirst(), c.join("before", false)
	alone, after := c.join("measure", true), c.join("after", false)
	if _, hasBegun := before.beginsWithin(time.Minute); !hasBegun {
		t.Fatal("a command that stood before it does not use the room")
	}
	first.end()
	for name, one := range map[string]*waiter{"measure": alone, "after": after} {
		if _, hasBegun := one.beginsWithin(5 * time.Minute); hasBegun {
			t.Fatalf("%s began beside another one", name)
		}
	}
	before.end()
	if !alone.begins() {
		t.Fatal("with nothing beside it the command does not begin")
	}
	if _, hasBegun := after.beginsWithin(5 * time.Minute); hasBegun {
		t.Fatal("a second one began beside a command that wants to be alone")
	}
	alone.end()
	if !after.begins() {
		t.Error("after it the next one does not begin")
	}
}

func TestAWaitingCommandReadsWhatRunsAndWhatIsBeforeIt(t *testing.T) {
	t.Parallel()
	began := time.Date(2026, 12, 26, 10, 3, 0, 0, time.Local)
	test, build := Work{Command: "make test", Began: began}, Work{Command: "pnpm build", Began: began.Add(7 * time.Minute)}
	const start = "Heavy work takes turns on this computer, so this one waits. "
	for _, one := range []struct {
		line   Line
		wanted string
	}{
		{Line{Running: []Work{test}}, "1 runs now: make test (since 10:03). This one is next."},
		{Line{Running: []Work{test}, Before: []Work{{}}}, "1 runs now: make test (since 10:03). 1 waits before this one."},
		{Line{Running: []Work{test, build}, Before: []Work{{}, {}, {}}}, "2 run now: make test (since 10:03), pnpm build (since 10:10). 3 wait before this one."},
		{Line{Before: []Work{{}, {}}}, "2 wait before this one."},
		{Line{Running: []Work{{Command: "make test", Folder: "shop", Began: began}}}, "1 runs now: make test in shop (since 10:03). This one is next."},
	} {
		if words := waitingWords(one.line); words != start+one.wanted {
			t.Errorf("%+v reads %q", one.line, words)
		}
	}
}
