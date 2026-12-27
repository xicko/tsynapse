package power

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/godbus/dbus/v5"

	"github.com/xicko/tsynapse/server/internal/node/bustest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const ownUser = 1000

type fakeLoginService struct {
	flagless bool
	unsaved  bool
	quiet    bool

	mutex  sync.Mutex
	locked bool
	asked  []string
}

func (f *fakeLoginService) bus(t *testing.T) loginBus {
	t.Helper()
	bus := bustest.New(t, f.answer)
	return loginBus{user: ownUser, dial: bus.Dial, dialDesktop: bus.Dial}
}

func (f *fakeLoginService) answer(question bustest.Question) (body []any, problem string) {
	member := question.Member
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if !strings.HasPrefix(member, "Can") && !strings.HasPrefix(member, "List") && member != "Get" && member != "IsInhibited" {
		f.asked = append(f.asked, fmt.Sprint(member, " ", dbus.SignatureOf(question.Body...), " ", question.Body))
	}
	switch member {
	case "CanSuspend":
		return []any{"yes"}, ""
	case "CanPowerOff":
		return []any{"challenge"}, ""
	case "CanReboot":
		return []any{"na"}, ""
	case "IsInhibited":
		return []any{f.unsaved && question.Body[0] == uint32(1)}, ""
	case "ListInhibitors":
		if f.quiet {
			return []any{[]inhibitor{}}, ""
		}
		return []any{[]inhibitor{{What: "shutdown", Who: "an editor", Why: "unsaved", Mode: "block", User: ownUser, PID: 7}}}, ""
	case "ListSessions":
		return []any{[]listedSession{
			{ID: "1", User: ownUser, Name: "me", Path: "/session/text"},
			{ID: "2", User: ownUser, Name: "me", Seat: "seat0", Path: "/session/desktop"},
			{ID: "3", User: 1001, Name: "other", Seat: "seat0", Path: "/session/other"},
		}}, ""
	case "Get":
		return []any{f.property(question.Path, question.Body[1])}, ""
	case "Lock":
		f.locked = true
	case "PowerOffWithFlags":
		if f.flagless {
			return nil, unknownMethod
		}
	}
	return nil, ""
}

func (f *fakeLoginService) property(path dbus.ObjectPath, name any) dbus.Variant {
	switch name {
	case "LockedHint":
		return dbus.MakeVariant(f.locked)
	case "State":
		return dbus.MakeVariant("active")
	default:
		if path == "/session/text" {
			return dbus.MakeVariant("tty")
		}
		return dbus.MakeVariant("wayland")
	}
}

func (f *fakeLoginService) take() []string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	taken := f.asked
	f.asked = nil
	return taken
}

func TestWhatLogindIsAsked(t *testing.T) {
	t.Parallel()
	service := &fakeLoginService{}
	computer := linux{manager: service.bus(t)}
	offer := computer.Look(t.Context())
	if !slices.Equal(offer.Actions, []nodelink.PowerAction{nodelink.PowerSleep, nodelink.PowerLock}) {
		t.Fatalf("offer = %+v", offer)
	}
	if asked := service.take(); len(asked) != 0 {
		t.Fatalf("looking changed something: %q", asked)
	}
	for _, step := range []struct {
		change nodelink.PowerChange
		err    string
		asked  []string
	}{
		{nodelink.PowerChange{Action: nodelink.PowerShutDown}, "stopped by an editor", nil},
		{nodelink.PowerChange{Action: nodelink.PowerSleep}, "", []string{"Suspend b [false]"}},
		{nodelink.PowerChange{Action: nodelink.PowerShutDown, Force: true}, "", []string{"PowerOffWithFlags t [16]"}},
		{nodelink.PowerChange{Action: nodelink.PowerRestart, Force: true}, "", []string{"RebootWithFlags t [16]"}},
		{nodelink.PowerChange{Action: nodelink.PowerLock}, "", []string{"Lock  []"}},
	} {
		err := computer.Start(t.Context(), step.change)
		if (err == nil) != (step.err == "") || err != nil && err.Error() != step.err {
			t.Fatalf("%+v = %v, want %q", step.change, err, step.err)
		}
		if asked := service.take(); !slices.Equal(asked, step.asked) {
			t.Fatalf("%+v asked %q, want %q", step.change, asked, step.asked)
		}
	}
}

func TestAnOlderLogindIsForcedWithoutFlags(t *testing.T) {
	t.Parallel()
	service := &fakeLoginService{flagless: true}
	if err := (linux{manager: service.bus(t)}).Start(t.Context(), nodelink.PowerChange{Action: nodelink.PowerShutDown, Force: true}); err != nil {
		t.Fatal(err)
	}
	if asked := service.take(); !slices.Equal(asked, []string{"PowerOffWithFlags t [16]", "PowerOff b [false]"}) {
		t.Fatalf("asked %q", asked)
	}
}

func TestAProgramOnTheDesktopWithUnsavedWork(t *testing.T) {
	t.Parallel()
	service := &fakeLoginService{quiet: true, unsaved: true}
	restart := nodelink.PowerChange{Action: nodelink.PowerRestart}
	if err := (linux{manager: service.bus(t)}).Start(t.Context(), restart); !errors.Is(err, errUnsaved) {
		t.Fatalf("restart = %v", err)
	}
	saved := &fakeLoginService{quiet: true}
	if err := (linux{manager: saved.bus(t)}).Start(t.Context(), restart); err != nil {
		t.Fatal(err)
	}
	if asked := saved.take(); !slices.Equal(asked, []string{"Reboot b [false]"}) {
		t.Fatalf("asked %q", asked)
	}
}
