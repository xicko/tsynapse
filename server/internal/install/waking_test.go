package install

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/wake"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	allowsCard     = "powercfg /deviceenablewake Example Gigabit #2"
	stopsFastStart = `reg add HKLM\Example Key /v HiberbootEnabled /d 0 /f`
)

func (m *machine) isHardToWake(repairWorks bool) {
	stops := map[string]wake.Obstacle{
		allowsCard:     {Check: nodelink.WakeCheckMayWake, Repair: []string{"powercfg", "/deviceenablewake", "Example Gigabit #2"}},
		stopsFastStart: {Check: nodelink.WakeCheckFastStartup, Repair: []string{"reg", "add", `HKLM\Example Key`, "/v", "HiberbootEnabled", "/d", "0", "/f"}},
	}
	m.stopsWaking = func(context.Context) []wake.Obstacle {
		var left []wake.Obstacle
		for _, command := range []string{allowsCard, stopsFastStart} {
			if !repairWorks || !slices.Contains(m.commands, command) {
				left = append(left, stops[command])
			}
		}
		return left
	}
	if !repairWorks {
		m.answers["powercfg"] = func() (string, error) { return "", errors.New("access is denied") }
	}
}

func TestTheInstallationOffersToLetAComputerWake(t *testing.T) {
	const byHand = `powercfg /deviceenablewake 'Example Gigabit #2'`
	for name, test := range map[string]struct {
		answers  string
		isAlone  bool
		fails    bool
		changes  bool
		says     string
		saysHand bool
	}{
		"a yes changes it":               {answers: "Y\n", changes: true, says: "changed. Your other devices can wake this computer"},
		"a no changes nothing":           {answers: "n\n", says: "nothing of this was changed"},
		"only confirming is a no":        {answers: "\n", says: "nothing of this was changed"},
		"a person who leaves":            {answers: "", says: "nothing of this was changed"},
		"another word is asked again":    {answers: "maybe\nyes\n", changes: true, says: "changed."},
		"nobody is there":                {isAlone: true, says: "Run as administrator", saysHand: true},
		"Windows refuses one of the two": {answers: "yes\n", fails: true, changes: true, says: "this could not be changed: its network card may not wake", saysHand: true},
	} {
		t.Run(name, func(t *testing.T) {
			laptop := newMachine(t, "windows")
			laptop.isHardToWake(!test.fails)
			if !test.isAlone {
				laptop.sits(test.answers)
			}
			output := laptop.mustInstall(t, Options{Hub: hubAddress, HubDevice: hubDevice})
			if !strings.Contains(output, "- its network card may not wake the computer\n") || !strings.Contains(output, test.says) {
				t.Errorf("it says %s", output)
			}
			if strings.Contains(output, byHand) != test.saysHand {
				t.Errorf("about the command it says %s", output)
			}
			for _, command := range []string{allowsCard, stopsFastStart} {
				if slices.Contains(laptop.commands, command) != test.changes {
					t.Errorf("after %q it ran %q", test.answers, laptop.commands)
				}
			}
		})
	}
}

func TestAComputerThatWakesIsAskedNothing(t *testing.T) {
	laptop := newMachine(t, "windows")
	laptop.sits("yes\n")
	if output := laptop.mustInstall(t, Options{Hub: hubAddress, HubDevice: hubDevice}); strings.Contains(output, "wake") {
		t.Errorf("it says %s", output)
	}
}

func TestAWindowsComputerIsReachedAfterARestart(t *testing.T) {
	const repair = "tailscale set --unattended=true"
	for name, test := range map[string]struct {
		system, answers string
		runs, saysHand  bool
	}{
		"a yes changes it":       {system: "windows", answers: "y\n", runs: true},
		"a no names the command": {system: "windows", answers: "n\n", saysHand: true},
		"nobody is there":        {system: "windows", saysHand: true},
		"only Windows has this":  {system: "linux", answers: "y\n"},
	} {
		t.Run(name, func(t *testing.T) {
			laptop := newMachine(t, test.system)
			laptop.needsSomeoneIn = func(context.Context, string) bool { return !laptop.ran(repair) }
			if test.answers != "" {
				laptop.sits(test.answers)
			}
			output := laptop.mustInstall(t, ourHub)
			if laptop.ran(repair) != test.runs || strings.Contains(output, repair) != test.saysHand {
				t.Errorf("ran %q and said\n%s", laptop.commands, output)
			}
		})
	}
}
