package processes

import (
	"os"
	"slices"
	"testing"
	"time"
)

func TestAProgramIsNamedByItsFileAndNeverByItsArguments(t *testing.T) {
	t.Parallel()
	for path, want := range map[string]string{
		"/usr/bin/node": "node",
		"/home/someone/.local/share/claude/versions/2.1.358": "claude",
		"/opt/tsyn/tsyn (deleted)":                           "tsyn",
		"/Applications/Example Browser.app/Contents/Frameworks/Example Helper.app/Contents/MacOS/Example Helper": "Example Browser",
		"": "",
	} {
		if name := programAt(path); name != want {
			t.Errorf("%q is called %q, want %q", path, name, want)
		}
	}
}

func TestProcessesOfOneProgramCountTogether(t *testing.T) {
	t.Parallel()
	before := map[int]running{
		1: {name: "browser", started: 1, spent: time.Second},
		2: {name: "browser", started: 1, spent: time.Second},
		3: {name: "editor", started: 1, spent: 90 * time.Second},
	}
	now := map[int]running{
		1: {name: "browser", started: 1, spent: 2 * time.Second, memory: 100},
		2: {name: "browser", started: 1, spent: 3 * time.Second, memory: 50},
		3: {name: "editor", started: 7, spent: 95 * time.Second, memory: 70},
	}
	want := []Program{{Name: "browser", Processes: 2, Processor: 30, Memory: 150}, {Name: "editor", Processes: 1, Memory: 70}}
	if found := largest(before, now, 10*time.Second); !slices.Equal(found, want) {
		t.Errorf("found %+v, want %+v", found, want)
	}
}

func TestABusyProgramIsShownAlthoughItIsSmall(t *testing.T) {
	t.Parallel()
	before, now := map[int]running{}, map[int]running{}
	for id := range 2 * mostPrograms {
		process := running{name: string(rune('a' + id)), started: 1, memory: int64(1000 - id)}
		before[id] = process
		if id == 2*mostPrograms-1 {
			process.spent = time.Second
		}
		now[id] = process
	}
	found := largest(before, now, 4*time.Second)
	if len(found) != mostPrograms+1 || found[mostPrograms].Processor != 25 {
		t.Errorf("found %+v", found)
	}
}

func TestThisProgramIsAmongTheRunningOnes(t *testing.T) {
	t.Parallel()
	found, err := listRunning()
	own := found[os.Getpid()]
	if err != nil || own.name == "" || own.memory <= 0 || own.started == 0 {
		t.Errorf("this program is %+v, %v", own, err)
	}
	if programs, err := new(Programs).Largest(t.Context()); err != nil || len(programs) == 0 {
		t.Errorf("the largest are %+v, %v", programs, err)
	}
}
