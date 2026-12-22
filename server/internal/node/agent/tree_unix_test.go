//go:build darwin || linux

package agent

import (
	"os"
	"slices"
	"testing"
)

func TestRelatedProcesses(t *testing.T) {
	t.Parallel()
	leader := member{id: 10, group: 10, started: 1}
	shell := member{id: 50, parent: 10, group: 50, started: 3}
	processes := []member{
		{id: 1, parent: 0, group: 1},
		{id: 5, parent: 1, group: 5},
		leader,
		{id: 11, parent: 10, group: 10},
		{id: 12, parent: 1, group: 10},
		{id: 13, parent: 11, group: 13},
		{id: 14, parent: 13, group: 14},
		{id: 20, parent: 1, group: 20, marked: true},
		{id: 21, parent: 20, group: 21},
		{id: 30, parent: 1, group: 30, started: 7},
		{id: 31, parent: 1, group: 31, started: 9},
		{id: 40, parent: 5, group: 40},
		{id: 51, parent: 1, group: 50},
		{id: 52, parent: 51, group: 52},
	}
	known := family{}.with([]member{leader, shell, {id: 30, group: 30, started: 7}, {id: 31, group: 31, started: 8}})
	found := func(processes []member, known family, self int) []int {
		var ids []int
		for _, process := range related(processes, known, self) {
			ids = append(ids, process.id)
		}
		return ids
	}
	if got, want := found(processes, known, 5), []int{10, 11, 12, 13, 14, 20, 21, 30, 51, 52}; !slices.Equal(got, want) {
		t.Errorf("related() = %v, want %v", got, want)
	}
	reused := slices.Clone(processes)
	reused[2].started = 2
	reused = append(reused, member{id: 50, parent: 1, group: 50, started: 4})
	if got, want := found(reused, known, 5), []int{20, 21, 30}; !slices.Equal(got, want) {
		t.Errorf("related() after the ids were used again = %v, want %v", got, want)
	}
	if got, want := found(processes, family{}, 20), []int(nil); !slices.Equal(got, want) {
		t.Errorf("related() without a leader = %v, want %v", got, want)
	}
}

func TestAGroupIsForgottenWhenItIsEmpty(t *testing.T) {
	t.Parallel()
	shell := member{id: 50, group: 50, started: 3}
	orphan := member{id: 51, group: 50, started: 4}
	known := family{}.with([]member{shell, orphan}).with([]member{orphan})
	if known.groups[50] != 3 || !known.has(orphan) || known.has(shell) {
		t.Fatalf("known = %+v", known)
	}
	if known = known.with(nil); len(known.groups)+len(known.processes) != 0 {
		t.Fatalf("ended processes are still known: %+v", known)
	}
}

func TestProcessesAreListedWithTheirMarker(t *testing.T) {
	t.Parallel()
	processes, err := listProcesses("PATH=" + os.Getenv("PATH"))
	if err != nil {
		t.Fatal(err)
	}
	index := slices.IndexFunc(processes, func(process member) bool { return process.id == os.Getpid() })
	if index < 0 || !processes[index].marked || processes[index].parent != os.Getppid() || processes[index].started == 0 {
		t.Fatalf("this process is not described: %d", index)
	}
	if unmarked, err := listProcesses("NOT_SET_ANYWHERE=1"); err != nil || slices.ContainsFunc(unmarked, func(process member) bool { return process.marked }) {
		t.Fatalf("a process carries a marker that nobody set: %v", err)
	}
}
