//go:build darwin || linux

package processes

import (
	"bufio"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/until"
)

func startNamed(t *testing.T, work string) (name string) {
	t.Helper()
	name = "ends-" + uuid.NewString()
	path := filepath.Join(t.TempDir(), name)
	copyProgram(t, path)
	command := helper(work)
	command.Path, command.Args = path, []string{path}
	command.Stdout = nil
	output, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan struct{})
	reader := bufio.NewReader(output)
	if _, err := reader.ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	go func() {
		defer close(ended)
		_ = command.Wait()
	}()
	t.Cleanup(func() {
		_ = command.Process.Kill()
		until.Received(t, ended)
	})
	return name
}

func copyProgram(t *testing.T, path string) {
	t.Helper()
	own, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if told, err := exec.CommandContext(t.Context(), "cp", own, path).CombinedOutput(); err != nil {
		t.Fatalf("copy this program: %v, %s", err, told)
	}
}

func TestAProgramEndsWhenItIsAsked(t *testing.T) {
	t.Parallel()
	name, other := startNamed(t, "wait"), startNamed(t, "wait")
	if left, err := new(Programs).End(t.Context(), name, false); left != 0 || err != nil {
		t.Errorf("%d are left, %v", left, err)
	}
	if _, err := new(Programs).End(t.Context(), name, false); !errors.Is(err, ErrNotRunning) {
		t.Errorf("a program that ended says %v", err)
	}
	if found, err := listRunning(); err != nil || len(ownOf(found, other)) != 1 {
		t.Errorf("another program ended with it, %v", err)
	}
}

func TestAProgramThatRefusesEndsOnlyByForce(t *testing.T) {
	t.Parallel()
	name := startNamed(t, "ignore")
	if left, err := new(Programs).End(t.Context(), name, false); left != 1 || err != nil {
		t.Errorf("%d are left, %v", left, err)
	}
	if left, err := new(Programs).End(t.Context(), name, true); left != 0 || err != nil {
		t.Errorf("by force %d are left, %v", left, err)
	}
}

func TestWhatThisProgramNeedsCannotBeEnded(t *testing.T) {
	t.Parallel()
	self := os.Getpid()
	found := map[int]running{
		-1: {name: "systemd"}, -2: {name: "session", parent: -1, isOwn: true}, self: {name: "node", parent: -2, isOwn: true},
		-3: {name: "editor", parent: -1, isOwn: true}, -4: {name: "database", parent: -1},
	}
	kept := keptBy(found, self)
	for name, want := range map[string]bool{
		"node": true, "NODE": true, "session": true, "systemd": true, "Tailscale": true, "tailscaled": true, "explorer": true, "wslhost": true, "": true, "editor": false,
	} {
		if kept.has(name) != want {
			t.Errorf("%q is kept: %v", name, !want)
		}
	}
	for _, program := range largest(nil, found, 1) {
		if program.CanEnd != (program.Name == "editor") {
			t.Errorf("%s can be ended: %v", program.Name, program.CanEnd)
		}
	}
	if _, err := new(Programs).End(t.Context(), found[-1].name, true); !errors.Is(err, ErrNeeded) {
		t.Errorf("the system answers %v", err)
	}
	running, err := listRunning()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := new(Programs).End(t.Context(), running[self].name, true); !errors.Is(err, ErrNeeded) {
		t.Errorf("this program answers %v", err)
	}
}

func TestAnIDThatWasGivenToAnotherProgramIsLeftAlone(t *testing.T) {
	t.Parallel()
	name := startNamed(t, "wait")
	found, err := listRunning()
	if err != nil {
		t.Fatal(err)
	}
	earlier := map[int]running{}
	for id, process := range ownOf(found, name) {
		process.started--
		earlier[id] = process
	}
	stop(t.Context(), earlier, true)
	if found, err := listRunning(); err != nil || len(ownOf(found, name)) != 1 {
		t.Errorf("the program that has the id now is gone, %v", err)
	}
}

func TestAFamilyEndsWithItsChildrenAlsoWhenOneRefuses(t *testing.T) {
	t.Parallel()
	name := startNamed(t, "ignore")
	found, err := listRunning()
	if err != nil {
		t.Fatal(err)
	}
	for id := range ownOf(found, name) {
		EndWithChildren(t.Context(), id, 100*time.Millisecond)
	}
	if found, err := listRunning(); err != nil || len(ownOf(found, name)) != 0 {
		t.Errorf("a program that refuses goes on, %v", err)
	}
}

func TestAFamilyHasOnlyWhatItsMembersStarted(t *testing.T) {
	t.Parallel()
	found := map[int]running{
		10: {started: 5}, 11: {parent: 10, started: 6}, 12: {parent: 11, started: 6},
		13: {parent: 10, started: 4}, 14: {parent: 1, started: 7}, 15: {parent: 20, started: 9}, 20: {started: 8},
	}
	family := familyIn(found, map[int]running{10: {started: 5}, 20: {started: 3}})
	if ids := slices.Sorted(maps.Keys(family)); !slices.Equal(ids, []int{10, 11, 12}) {
		t.Errorf("the family is %v", ids)
	}
}
