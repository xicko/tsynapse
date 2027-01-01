package idle

import (
	"context"
	"errors"
	"maps"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node/bustest"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	unknownService = "org.freedesktop.DBus.Error.ServiceUnknown"
	screenPath     = dbus.ObjectPath("/session/screen")
	longestTest    = time.Minute
)

type place struct {
	ID   string
	Path dbus.ObjectPath
}

type fakeDesktop struct {
	mutex    sync.Mutex
	session  map[string]any
	unused   time.Duration
	isMute   bool
	noScreen bool
	followed chan struct{}
}

func atTheScreen(changes map[string]any) *fakeDesktop {
	session := map[string]any{
		"Active": true, "Remote": false, "LockedHint": false, "IdleHint": false, "IdleSinceHint": uint64(0),
		"Seat": place{ID: "seat0", Path: "/seat/seat0"},
	}
	maps.Copy(session, changes)
	return &fakeDesktop{session: session, isMute: true, followed: make(chan struct{}, 1)}
}

func (f *fakeDesktop) answer(question bustest.Question) (body []any, problem string) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	switch question.Member {
	case "GetUser":
		return []any{dbus.ObjectPath("/user/own")}, ""
	case "Get":
		if f.noScreen {
			return []any{dbus.MakeVariant(place{Path: "/"})}, ""
		}
		return []any{dbus.MakeVariant(place{ID: "2", Path: screenPath})}, ""
	case "GetAll":
		known := map[string]dbus.Variant{}
		for name, value := range f.session {
			known[name] = dbus.MakeVariant(value)
		}
		return []any{known}, ""
	case "GetIdletime":
		if f.isMute {
			return nil, unknownService
		}
		return []any{uint64(f.unused.Milliseconds())}, ""
	case "AddMatch":
		f.followed <- struct{}{}
	}
	return nil, ""
}

func (f *fakeDesktop) start(t *testing.T) (desktop, *bustest.Bus) {
	t.Helper()
	bus := bustest.New(t, f.answer)
	return desktop{user: 1000, system: bus.Dial, session: bus.Dial}, bus
}

func TestWhatADesktopSaysAboutItsPerson(t *testing.T) {
	t.Parallel()
	anHourAgo := uint64(clock.Now().Add(-time.Hour).UnixMicro())
	for name, step := range map[string]struct {
		desktop *fakeDesktop
		change  func(*fakeDesktop)
		want    State
		isMute  bool
	}{
		"a desktop that counts":              {desktop: atTheScreen(nil), change: counts(3 * time.Second), want: State{Unused: 3 * time.Second}},
		"a desktop that counts, now locked":  {desktop: atTheScreen(map[string]any{"LockedHint": true}), change: counts(3 * time.Second), want: State{Unused: 3 * time.Second, IsAway: true}},
		"a desktop that counts, no logind":   {desktop: atTheScreen(nil), change: func(f *fakeDesktop) { counts(time.Second)(f); f.noScreen = true }, want: State{Unused: time.Second}},
		"somebody else at the screen":        {desktop: atTheScreen(map[string]any{"Active": false}), want: State{IsAway: true}},
		"a session from another computer":    {desktop: atTheScreen(map[string]any{"Remote": true}), want: State{IsAway: true}},
		"a session without a screen here":    {desktop: atTheScreen(map[string]any{"Seat": place{Path: "/"}}), want: State{IsAway: true}},
		"a desktop that says when it rests":  {desktop: atTheScreen(map[string]any{"IdleHint": true, "IdleSinceHint": anHourAgo}), want: State{Unused: time.Hour, IsAway: true}},
		"a desktop that said when it rested": {desktop: atTheScreen(map[string]any{"IdleSinceHint": anHourAgo}), want: State{}},
		"a desktop that never says it":       {desktop: atTheScreen(nil), isMute: true},
		"no desktop":                         {desktop: atTheScreen(nil), change: func(f *fakeDesktop) { f.noScreen = true }, isMute: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if step.change != nil {
				step.change(step.desktop)
			}
			here, _ := step.desktop.start(t)
			got, err := here.look(t.Context())
			late := got.Unused - step.want.Unused
			isRight := late == 0 || step.want.Unused == time.Hour && late > 0 && late < longestTest
			if errors.Is(err, errSilent) != step.isMute || err != nil && !step.isMute || got.IsAway != step.want.IsAway || !isRight {
				t.Fatalf("look() = %+v, %v, want %+v", got, err, step.want)
			}
		})
	}
}

func counts(unused time.Duration) func(*fakeDesktop) {
	return func(f *fakeDesktop) { f.isMute, f.unused = false, unused }
}

func TestTheLockOfADesktopIsHeard(t *testing.T) {
	t.Parallel()
	fake := atTheScreen(nil)
	here, bus := fake.start(t)
	began, heard, ended := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	ctx, stop := context.WithCancel(t.Context())
	go func() { ended <- here.follow(ctx, func() { began <- struct{}{} }, func() { heard <- struct{}{} }) }()
	until.Received(t, fake.followed)
	until.Received(t, began)
	for _, isLocked := range []bool{true, false} {
		if err := bus.Signal(screenPath, properties, "PropertiesChanged", sessionName, map[string]dbus.Variant{"LockedHint": dbus.MakeVariant(isLocked)}, []string{}); err != nil {
			t.Fatal(err)
		}
		until.Received(t, heard)
	}
	stop()
	if err := until.Received(t, ended); !errors.Is(err, context.Canceled) {
		t.Fatalf("follow() = %v", err)
	}
}

func TestABusThatEndsIsNoticed(t *testing.T) {
	t.Parallel()
	fake := atTheScreen(nil)
	here, bus := fake.start(t)
	ended := make(chan error, 1)
	go func() { ended <- here.follow(t.Context(), func() {}, func() {}) }()
	until.Received(t, fake.followed)
	if err := bus.HangUp(); err != nil {
		t.Fatal(err)
	}
	if err := until.Received(t, ended); err == nil || errors.Is(err, context.Canceled) {
		t.Fatalf("follow() = %v", err)
	}
}

func TestWhoSitsAtTheScreen(t *testing.T) {
	for name, one := range map[string]struct {
		session  map[string]any
		noScreen bool
		want     bool
	}{
		"at the screen":           {nil, false, true},
		"locked":                  {map[string]any{"LockedHint": true}, false, true},
		"idle":                    {map[string]any{"IdleHint": true}, false, true},
		"another account":         {map[string]any{"Active": false}, false, false},
		"from another computer":   {map[string]any{"Remote": true}, false, false},
		"without a screen at all": {map[string]any{"Seat": place{Path: "/"}}, false, false},
		"nobody is logged in":     {nil, true, false},
	} {
		t.Run(name, func(t *testing.T) {
			fake := atTheScreen(one.session)
			fake.noScreen = one.noScreen
			desktop, _ := fake.start(t)
			if got, err := desktop.inFront(t.Context()); err != nil || got != one.want {
				t.Fatalf("in front = %v, %v, want %v", got, err, one.want)
			}
		})
	}
}
