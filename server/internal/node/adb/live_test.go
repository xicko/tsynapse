//go:build unix

package adb

import (
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/adb/adbtest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestWhatALiveViewRuns(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.List(phoneSerial + " device")
	executor := newExecutor(t, phone.Path)
	for name, test := range map[string]struct {
		command []string
		runs    []string
		program string
	}{
		"nothing":            {nil, []string{"shell"}, ""},
		"the shell":          {[]string{"shell"}, []string{"shell"}, ""},
		"the log":            {[]string{"logcat", "-v", "time"}, []string{"logcat", "-v", "time"}, "logcat"},
		"a program":          {[]string{"shell", "top"}, []string{"shell", "-t", "top"}, "top"},
		"one line":           {[]string{"shell", "top -d 1"}, []string{"shell", "-t", "top -d 1"}, "top"},
		"options are kept":   {[]string{"shell", "-T", "top"}, []string{"shell", "-T", "top"}, "top"},
		"an unusual command": {[]string{"shell", "PASS=1 run"}, []string{"shell", "-t", "PASS=1 run"}, unknownProgram},
	} {
		view, err := executor.LiveView(t.Context(), nodelink.TerminalOpen{Serial: phoneSerial, Command: test.command})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		view.Ended()
		if want := slices.Concat([]string{phone.Path, "-s", phoneSerial}, test.runs); !slices.Equal(view.Arguments, want) || view.Path != phone.Path {
			t.Errorf("%s runs %q, want %q", name, view.Arguments, want)
		}
		if view.Program != test.program {
			t.Errorf("%s is called %q, want %q", name, view.Program, test.program)
		}
	}
}

func TestAPhoneOnACableIsReachedByItsNumber(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.ListCables("0123*(4) device usb:1-1 model:Sample transport_id:7")
	executor := newExecutor(t, phone.Path)
	serial := nodelink.OnCable("7")
	if _, err := executor.Do(t.Context(), serial, time.Minute, "shell", "true"); err != nil {
		t.Fatal(err)
	}
	view, err := executor.LiveView(t.Context(), nodelink.TerminalOpen{Serial: serial, Command: []string{"logcat"}})
	if err != nil {
		t.Fatal(err)
	}
	view.Ended()
	if want := []string{phone.Path, "-t", "7", "logcat"}; !slices.Equal(view.Arguments, want) {
		t.Fatalf("the live view runs %q, want %q", view.Arguments, want)
	}
	if _, err := executor.LiveView(t.Context(), nodelink.TerminalOpen{Serial: nodelink.OnCable("8")}); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Fatalf("a cable that is not there gives %v", err)
	}
	if calls := phone.Calls(); !slices.Equal(calls, []string{"-t 7 shell true", "devices -l", "devices -l"}) || !slices.Equal(calls, phone.CallsThatSeeCables()) || executor.network.IsRunning() {
		t.Fatalf("adb was called with %q", calls)
	}
}

func TestALiveViewThatIsRefused(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.List(phoneSerial+" offline", "100.64.0.8:5555 device")
	executor := newExecutor(t, phone.Path)
	for name, test := range map[string]struct {
		request nodelink.TerminalOpen
		code    nodelink.Code
	}{
		"no phone":               {nodelink.TerminalOpen{Command: []string{"logcat"}}, nodelink.CodeInvalid},
		"an option as the phone": {nodelink.TerminalOpen{Serial: "-a", Command: []string{"logcat"}}, nodelink.CodeInvalid},
		"the computer itself":    {nodelink.TerminalOpen{Serial: phoneSerial, Command: []string{"kill-server"}}, nodelink.CodeInvalid},
		"files of the computer":  {nodelink.TerminalOpen{Serial: phoneSerial, Command: []string{"push", "/etc/hosts", "/sdcard"}}, nodelink.CodeInvalid},
		"a phone that is away":   {nodelink.TerminalOpen{Serial: phoneSerial}, nodelink.CodeUnavailable},
		"an unknown phone":       {nodelink.TerminalOpen{Serial: "100.64.0.9:5555"}, nodelink.CodeUnavailable},
	} {
		if _, err := executor.LiveView(t.Context(), test.request); !nodelink.HasCode(err, test.code) {
			t.Errorf("%s: error = %v, want %s", name, err, test.code)
		}
	}
}

func TestAConnectionStaysOpenWhileItIsShownLive(t *testing.T) {
	t.Parallel()
	phone := adbtest.New(t)
	phone.AnswerConnect("connected to " + phoneSerial)
	phone.ListAfterConnect(phoneSerial + " device")
	executor := newExecutor(t, phone.Path)
	if _, err := call[nodelink.ADBDevice](t.Context(), t, executor, nodelink.MethodADBConnect, nodelink.ADBConnect{Serial: phoneSerial}); err != nil {
		t.Fatal(err)
	}
	view, err := executor.LiveView(t.Context(), nodelink.TerminalOpen{Serial: phoneSerial, Command: []string{"logcat"}})
	if err != nil {
		t.Fatal(err)
	}
	executor.letTimePass(2 * idleLimit)
	executor.closeIdle(t.Context())
	if disconnects(phone) != 0 {
		t.Fatal("the connection was closed under a live view")
	}
	view.Ended()
	executor.closeIdle(t.Context())
	if disconnects(phone) != 0 {
		t.Fatal("the end of a live view did not count as use")
	}
	executor.letTimePass(idleLimit)
	executor.closeIdle(t.Context())
	if disconnects(phone) != 1 {
		t.Fatal("the connection stayed open after the live view")
	}
}

type otherViews struct {
	LiveViews
	busy, holds string
	closed      bool
}

func (o *otherViews) Busy() string  { return o.busy }
func (o *otherViews) Holds() string { return o.holds }
func (o *otherViews) Close()        { o.closed = true }

func TestEveryKindOfViewHoldsBackAnUpdate(t *testing.T) {
	t.Parallel()
	executor := newExecutor(t, adbtest.New(t).Path)
	if executor.Busy() != "" || executor.Holds() != "" {
		t.Fatal("a node without views is busy")
	}
	quiet, screens := &otherViews{}, &otherViews{busy: "a screen is shown", holds: "a view is open"}
	executor.ShowLiveIn(quiet, screens)
	if executor.Busy() != screens.busy || executor.Holds() != screens.holds {
		t.Fatalf("busy = %q, holds = %q", executor.Busy(), executor.Holds())
	}
	executor.Close()
	if !quiet.closed || !screens.closed {
		t.Fatal("a view stayed open")
	}
}
