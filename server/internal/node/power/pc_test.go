package power

import (
	"context"
	"encoding/binary"
	"errors"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type fakeWindows struct {
	awakeOnly bool
	desktop   desktopState
	code      uint32
	programs  int
	deaf      bool

	flags    []uint32
	suspends int
	locks    int
	finished int
}

func (w *fakeWindows) Sleeps() bool { return !w.awakeOnly }

func (w *fakeWindows) Suspend() error {
	w.suspends++
	return nil
}

func (w *fakeWindows) Shutdown(flags uint32) uint32 {
	w.flags = append(w.flags, flags)
	return w.code
}

func (w *fakeWindows) EndPrograms() (int, error) { return w.programs, nil }

func (w *fakeWindows) Desktop() (desktopState, error) { return w.desktop, nil }

func (w *fakeWindows) Lock(context.Context) (func(), error) {
	w.locks++
	w.desktop.IsLocked = !w.deaf
	return func() { w.finished++ }, nil
}

func TestWhatWindowsOffers(t *testing.T) {
	t.Parallel()
	all := pc{system: &fakeWindows{desktop: desktopState{IsThere: true}}}.Look(t.Context())
	if !slices.Equal(all.Actions, nodelink.PowerActions) || !all.Forces || len(all.Missing) != 0 {
		t.Fatalf("offer = %+v", all)
	}
	few := pc{system: &fakeWindows{awakeOnly: true}}.Look(t.Context())
	if !slices.Equal(few.Actions, []nodelink.PowerAction{nodelink.PowerShutDown, nodelink.PowerRestart}) {
		t.Fatalf("offer = %+v", few)
	}
	if reasonFor(few, nodelink.PowerLock) != errNobody.Error() || reasonFor(few, nodelink.PowerSleep) != errNoSleep.Error() {
		t.Fatalf("missing = %+v", few.Missing)
	}
}

func TestAPoliteShutdownForcesNothingAndIsNoFastStart(t *testing.T) {
	t.Parallel()
	const everyForce, fastStart = flagForceOthers | flagForceSelf | flagWithoutGrace, 0x200
	for change, want := range map[nodelink.PowerChange]uint32{
		{Action: nodelink.PowerShutDown}:              0x8,
		{Action: nodelink.PowerRestart}:               0x4,
		{Action: nodelink.PowerShutDown, Force: true}: 0x8 | everyForce,
		{Action: nodelink.PowerRestart, Force: true}:  0x4 | everyForce,
	} {
		system := &fakeWindows{}
		if err := (pc{system: system}).Start(t.Context(), change); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(system.flags, []uint32{want}) || want&fastStart != 0 {
			t.Errorf("%+v asked with %#x, want %#x", change, system.flags, want)
		}
	}
}

func TestWhatWindowsRefusesHasAReason(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		code     uint32
		force    bool
		programs int
		want     error
		blocked  bool
	}{
		"it already asks":          {code: codeInProgress},
		"its programs were ended":  {code: codeInProgress, force: true, programs: 12},
		"nothing could be ended":   {code: codeInProgress, force: true, want: errStillAsking},
		"somebody else is there":   {code: codeOthers, want: errOthersHere, blocked: true},
		"another one is planned":   {code: codeScheduled, want: errPlanned, blocked: true},
		"the account is not free":  {code: codeDenied, want: errMayNot},
		"something unknown failed": {code: 87, want: errors.New("the shutdown was refused with the error 87 of Windows")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			system := &fakeWindows{code: test.code, programs: test.programs}
			err := pc{system: system}.Start(t.Context(), nodelink.PowerChange{Action: nodelink.PowerShutDown, Force: test.force})
			if (err == nil) != (test.want == nil) || err != nil && err.Error() != test.want.Error() {
				t.Fatalf("Start() = %v, want %v", err, test.want)
			}
			if errors.As(err, &blockedError{}) != test.blocked {
				t.Errorf("%v can be forced: %t, want %t", err, !test.blocked, test.blocked)
			}
		})
	}
}

func TestWindowsLocksOnce(t *testing.T) {
	t.Parallel()
	lock := nodelink.PowerChange{Action: nodelink.PowerLock}
	system := &fakeWindows{desktop: desktopState{IsThere: true}}
	for range 2 {
		if err := (pc{system: system}).Start(t.Context(), lock); err != nil {
			t.Fatal(err)
		}
	}
	if system.locks != 1 || system.finished != 1 {
		t.Fatalf("locked %d times and tidied up %d times", system.locks, system.finished)
	}
	if err := (pc{system: &fakeWindows{}}).Start(t.Context(), lock); !errors.Is(err, errNobody) {
		t.Fatalf("a lock without a person = %v", err)
	}
	deaf := &fakeWindows{desktop: desktopState{IsThere: true}, deaf: true}
	if err := (pc{system: deaf}).Start(t.Context(), lock); !errors.Is(err, errStillOpen) || deaf.finished != 1 {
		t.Fatalf("a lock that did not happen = %v, tidied up %d times", err, deaf.finished)
	}
}

func TestTheLockRunsWhereThePersonIs(t *testing.T) {
	t.Parallel()
	encoded, err := lockTask("S-1-5-21-1&2", `C:\WINDOWS\system32`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(encoded, "\xff\xfe") {
		t.Fatalf("the task does not begin with the mark of UTF-16: %q", encoded[:4])
	}
	units := make([]uint16, 0, len(encoded)/2)
	for index := 2; index < len(encoded); index += 2 {
		units = append(units, binary.LittleEndian.Uint16([]byte(encoded[index:index+2])))
	}
	task := string(utf16.Decode(units))
	for _, part := range []string{
		"<LogonType>InteractiveToken</LogonType>",
		"<UserId>S-1-5-21-1&amp;2</UserId>",
		`<Command>C:\WINDOWS\system32\rundll32.exe</Command>`,
		"<Arguments>user32.dll,LockWorkStation</Arguments>",
	} {
		if !strings.Contains(task, part) {
			t.Errorf("the task lacks %s", part)
		}
	}
	if strings.Contains(task, "Trigger") {
		t.Error("the task would lock the computer by itself")
	}
}
