//go:build darwin || linux

package processes

import (
	"testing"
	"time"
)

func seconds(count int) time.Duration {
	return time.Duration(count) * time.Second
}

func table(listed ...member) map[int]member {
	processes := map[int]member{}
	for _, process := range listed {
		processes[process.id] = process
	}
	return processes
}

func TestEveryProcessIsBilledOnce(t *testing.T) {
	t.Parallel()
	agent := func(spent, reaped int) member {
		return member{id: 10, parent: 1, started: 1, spent: seconds(spent), reaped: seconds(reaped)}
	}
	shell := func(spent, reaped int) member {
		return member{id: 11, parent: 10, started: 2, spent: seconds(spent), reaped: seconds(reaped)}
	}
	compiler := func(spent int) member {
		return member{id: 12, parent: 11, started: 3, spent: seconds(spent)}
	}
	orphan := func(spent int) member { return member{id: 13, parent: 1, started: 4, spent: seconds(spent)} }
	for name, test := range map[string]struct {
		looks []map[int]member
		want  time.Duration
	}{
		"one that works":                       {[]map[int]member{table(agent(1, 0)), table(agent(4, 0))}, seconds(4)},
		"one that came and went between looks": {[]map[int]member{table(agent(1, 0)), table(agent(1, 7))}, seconds(8)},
		"one that was seen and then reaped": {[]map[int]member{
			table(agent(1, 0), shell(1, 0), compiler(5)),
			table(agent(1, 0), shell(1, 8)),
			table(agent(1, 9)),
		}, seconds(10)},
		"a whole branch that ended at once": {[]map[int]member{
			table(agent(1, 0), shell(1, 0), compiler(5)),
			table(agent(1, 9)),
		}, seconds(10)},
		"one that nobody waited for": {[]map[int]member{
			table(agent(1, 0), orphan(6)),
			table(agent(2, 0)),
		}, seconds(8)},
		"one whose parent does not wait": {[]map[int]member{
			table(agent(1, 0), shell(4, 0)),
			table(agent(1, 0)),
		}, seconds(5)},
		"an id that was used again": {[]map[int]member{
			table(agent(1, 0), orphan(6)),
			table(agent(1, 0), member{id: 13, parent: 10, started: 9, spent: seconds(2)}),
		}, seconds(9)},
		"nothing left": {[]map[int]member{table(agent(3, 2)), table()}, seconds(5)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var billed bill
			for _, look := range test.looks {
				billed.take(look)
			}
			if billed.total != test.want {
				t.Fatalf("billed %s, want %s", billed.total, test.want)
			}
		})
	}
}
