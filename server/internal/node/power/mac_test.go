package power

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type fakeMac struct {
	screen  string
	answer  string
	failure error
	started []string
}

func (f *fakeMac) run(_ context.Context, program string, arguments ...string) (string, error) {
	switch {
	case program == sleepProgram:
		f.started = append(f.started, program+" "+strings.Join(arguments, " "))
		return "Sleeping now...", nil
	case program == scriptProgram && arguments[len(arguments)-1] == askForScreen:
		return f.screen, f.failure
	default:
		f.started = append(f.started, program+" lock")
		return f.answer, f.failure
	}
}

func TestWhatAMacOffers(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		screen  string
		failure error
		sleep   error
		lock    error
	}{
		"its owner is there":     {screen: `{"person":"self","isLocked":false,"locks":true}`},
		"the login window":       {screen: `{"person":"nobody","isLocked":false,"locks":true}`, lock: errEmptyScreen},
		"somebody else is there": {screen: `{"person":"other","isLocked":false,"locks":true}`, sleep: errOtherPerson, lock: errOtherPerson},
		"a macOS without a lock": {screen: `{"person":"self","isLocked":false,"locks":false}`, lock: errNoMacLock},
		"an unknown answer":      {screen: "what", sleep: errMacSilent, lock: errMacSilent},
		"no answer":              {failure: errors.New("signal: segmentation fault"), sleep: errMacSilent, lock: errMacSilent},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			system := &fakeMac{screen: test.screen, failure: test.failure}
			offer := mac{run: system.run}.Look(t.Context())
			for action, want := range map[nodelink.PowerAction]error{
				nodelink.PowerSleep:    test.sleep,
				nodelink.PowerLock:     test.lock,
				nodelink.PowerShutDown: errMacAsks,
				nodelink.PowerRestart:  errMacAsks,
			} {
				if slices.Contains(offer.Actions, action) != (want == nil) || want != nil && reasonFor(offer, action) != want.Error() {
					t.Errorf("%s in %+v, want %v", action, offer, want)
				}
			}
			if offer.Forces || len(system.started) != 0 {
				t.Errorf("offer = %+v, and looking started %q", offer, system.started)
			}
		})
	}
}

func TestWhatAMacStarts(t *testing.T) {
	t.Parallel()
	system := &fakeMac{screen: `{"person":"self","isLocked":false,"locks":true}`, answer: "0"}
	computer := mac{run: system.run}
	lock := nodelink.PowerChange{Action: nodelink.PowerLock}
	for _, change := range []nodelink.PowerChange{{Action: nodelink.PowerSleep}, lock} {
		if err := computer.Start(t.Context(), change); err != nil {
			t.Fatal(err)
		}
	}
	if want := []string{"/usr/bin/pmset sleepnow", "/usr/bin/osascript lock"}; !slices.Equal(system.started, want) {
		t.Fatalf("started %q, want %q", system.started, want)
	}
	system.answer = "-1"
	if err := computer.Start(t.Context(), lock); err == nil || !strings.Contains(err.Error(), `"-1"`) {
		t.Fatalf("a refused lock = %v", err)
	}
	system.started, system.screen = nil, `{"person":"self","isLocked":true,"locks":true}`
	if err := computer.Start(t.Context(), lock); err != nil || len(system.started) != 0 {
		t.Fatalf("a locked Mac = %v, started %q", err, system.started)
	}
	if err := computer.Start(t.Context(), nodelink.PowerChange{Action: nodelink.PowerRestart}); !errors.Is(err, errMacAsks) {
		t.Fatalf("a restart = %v", err)
	}
}
