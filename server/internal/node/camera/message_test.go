//go:build linux && !madeupcamera

package camera

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/bustest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type desktopStandIn struct {
	bus      *bustest.Bus
	message  *screenMessage
	shown    chan []any
	closed   chan uint32
	gone     chan nodelink.CameraEnd
	isMute   atomic.Bool
	isAway   atomic.Bool
	isSilent atomic.Bool
	changed  chan func()
	lost     chan struct{}
	last     atomic.Uint32
}

func newDesktop(t *testing.T) *desktopStandIn {
	t.Helper()
	made := &desktopStandIn{shown: make(chan []any, 9), closed: make(chan uint32, 9), gone: make(chan nodelink.CameraEnd, 9), changed: make(chan func(), 1), lost: make(chan struct{})}
	made.bus = bustest.New(t, made.answer)
	made.message = &screenMessage{
		dial: made.bus.Dial,
		inFront: func(context.Context) (bool, error) {
			if made.isSilent.Load() {
				return false, errors.New("the bus does not answer")
			}
			return !made.isAway.Load(), nil
		},
		follow: func(life context.Context, changed func()) error {
			made.changed <- changed
			select {
			case <-made.lost:
				return errors.New("the bus ended")
			case <-life.Done():
				return life.Err()
			}
		},
		logger: slog.New(slog.DiscardHandler),
	}
	t.Cleanup(made.message.Remove)
	return made
}

func (d *desktopStandIn) answer(question bustest.Question) (body []any, problem string) {
	switch question.Member {
	case "Notify":
		if d.isMute.Load() {
			return nil, "org.freedesktop.DBus.Error.ServiceUnknown"
		}
		d.shown <- question.Body
		return []any{d.last.Add(1)}, ""
	case "CloseNotification":
		d.closed <- question.Body[0].(uint32)
	}
	return nil, ""
}

func (d *desktopStandIn) shows(t *testing.T, lookers ...looker) {
	t.Helper()
	if err := d.message.Show(t.Context(), lookers, func(why nodelink.CameraEnd) { d.gone <- why }); err != nil {
		t.Fatal(err)
	}
}

func (d *desktopStandIn) signals(t *testing.T, member string, body ...any) {
	t.Helper()
	if err := d.bus.Signal(messagePath, messageName, member, body...); err != nil {
		t.Fatal(err)
	}
}

func TestTheDesktopSaysWhoLooks(t *testing.T) {
	desktop := newDesktop(t)
	desktop.shows(t, looker{Login: "ann@example.com", Device: "<b>phone</b>"})
	said := until.Received(t, desktop.shown)
	if text := said[4].(string); !strings.Contains(text, "ann@example.com") || !strings.Contains(text, "from &lt;b&gt;phone") {
		t.Fatalf("the message says %q", text)
	}
	if actions := said[5].([]string); len(actions) != 2 || actions[0] != stopAction || said[7] != neverExpires {
		t.Fatalf("the message has the buttons %q and stays for %v", actions, said[7])
	}
	desktop.shows(t, looker{Login: "ann@example.com", Language: "mn"})
	if again := until.Received(t, desktop.shown); again[1] != uint32(1) || strings.Contains(again[4].(string), "looks at") {
		t.Fatalf("the second message replaces %v and says %q", again[1], again[4])
	}
	desktop.signals(t, "ActionInvoked", uint32(99), stopAction)
	desktop.signals(t, "ActionInvoked", uint32(2), stopAction)
	if why := until.Received(t, desktop.gone); why != nodelink.CameraStopped {
		t.Fatalf("the button ends with %q", why)
	}
	desktop.message.Remove()
	if id := until.Received(t, desktop.closed); id != 2 {
		t.Fatalf("message %d is taken away, want 2", id)
	}
}

func TestAMessageThatGoesAwayEndsTheView(t *testing.T) {
	for name, one := range map[string]struct {
		happens func(desktop *desktopStandIn)
		want    nodelink.CameraEnd
	}{
		"somebody closed it": {func(d *desktopStandIn) { d.signals(t, "NotificationClosed", uint32(1), dismissed) }, nodelink.CameraStopped},
		"another account": {func(d *desktopStandIn) {
			d.isAway.Store(true)
			until.Received(t, d.changed)()
		}, nodelink.CameraNobodyThere},
		"nobody can tell who sits there": {func(d *desktopStandIn) {
			d.isSilent.Store(true)
			until.Received(t, d.changed)()
		}, nodelink.CameraNobodyThere},
		"the session cannot be followed": {func(d *desktopStandIn) { d.lost <- struct{}{} }, nodelink.CameraNobodyThere},
		"the desktop refuses it":         {func(d *desktopStandIn) { d.signals(t, "NotificationClosed", uint32(1), uint32(4)) }, nodelink.CameraNobodyThere},
		"the desktop ended": {func(d *desktopStandIn) {
			if err := d.bus.HangUp(); err != nil {
				t.Error(err)
			}
		}, nodelink.CameraNobodyThere},
	} {
		t.Run(name, func(t *testing.T) {
			desktop := newDesktop(t)
			desktop.shows(t, looker{Login: "ann@example.com", Device: "phone"})
			one.happens(desktop)
			if why := until.Received(t, desktop.gone); why != one.want {
				t.Fatalf("the view ends with %q, want %q", why, one.want)
			}
		})
	}
}

func TestTheNextViewIsFollowedAfterTheBusEnded(t *testing.T) {
	for name, ends := range map[string]func(desktop *desktopStandIn) error{
		"of the system": func(d *desktopStandIn) error {
			d.lost <- struct{}{}
			return nil
		},
		"of the session": func(d *desktopStandIn) error { return d.bus.HangUp() },
	} {
		t.Run(name, func(t *testing.T) {
			desktop := newDesktop(t)
			desktop.shows(t, looker{Login: "ann@example.com", Device: "phone"})
			until.Received(t, desktop.changed)
			if err := ends(desktop); err != nil {
				t.Fatal(err)
			}
			if why := until.Received(t, desktop.gone); why != nodelink.CameraNobodyThere {
				t.Fatalf("the view ends with %q", why)
			}
			desktop.shows(t, looker{Login: "ann@example.com", Device: "phone"})
			desktop.isAway.Store(true)
			until.Received(t, desktop.changed)()
			if why := until.Received(t, desktop.gone); why != nodelink.CameraNobodyThere {
				t.Fatalf("the next view ends with %q", why)
			}
		})
	}
}

func TestADesktopWithoutMessagesOrPersonIsRefused(t *testing.T) {
	mute, away, silent := newDesktop(t), newDesktop(t), newDesktop(t)
	mute.isMute.Store(true)
	away.isAway.Store(true)
	silent.isSilent.Store(true)
	for _, desktop := range []*desktopStandIn{mute, away, silent} {
		err := desktop.message.Show(t.Context(), []looker{{Login: "ann@example.com"}}, func(nodelink.CameraEnd) {})
		if err == nil || whyOf(err) != nodelink.CameraNobodyThere {
			t.Errorf("the message was shown: %v", err)
		}
	}
}
