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
	}
	before := []member{{id: 30, started: 7}, {id: 31, started: 8}}
	found := func(processes []member, leader member, self int) []int {
		var ids []int
		for _, process := range related(processes, leader, before, self) {
			ids = append(ids, process.id)
		}
		return ids
	}
	if got, want := found(processes, leader, 5), []int{10, 11, 12, 13, 14, 20, 21, 30}; !slices.Equal(got, want) {
		t.Errorf("related() = %v, want %v", got, want)
	}
	reused := leader
	reused.started = 2
	if got, want := found(processes, reused, 5), []int{20, 21, 30}; !slices.Equal(got, want) {
		t.Errorf("related() after the id was used again = %v, want %v", got, want)
	}
	if got, want := found(processes, member{}, 20), []int{30}; !slices.Equal(got, want) {
		t.Errorf("related() without a leader = %v, want %v", got, want)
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
