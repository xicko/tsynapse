package processes

import (
	"cmp"
	"context"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const (
	mostPrograms = 10
	bundle       = ".app"
	deleted      = " (deleted)"
)

type Program struct {
	Name      string
	Processes int
	Processor float64
	Memory    int64
	CanEnd    bool
}

type running struct {
	name    string
	parent  int
	isOwn   bool
	started int64
	spent   time.Duration
	memory  int64
}

type Programs struct {
	mutex   sync.Mutex
	at      time.Time
	before  map[int]running
	largest []Program
}

func (p *Programs) Largest(ctx context.Context) ([]Program, error) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.largest != nil && clock.Since(p.at) < shortestLook {
		return p.largest, nil
	}
	if p.before == nil || clock.Since(p.at) > longestLook {
		if err := p.look(); err != nil {
			return nil, err
		}
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(firstLook - clock.Since(p.at)):
	}
	before, at := p.before, p.at
	if err := p.look(); err != nil {
		return nil, err
	}
	p.largest = largest(before, p.before, p.at.Sub(at)*time.Duration(Processors()))
	return p.largest, nil
}

func (p *Programs) look() error {
	at := time.Now()
	found, err := listRunning()
	if err != nil {
		return err
	}
	p.at, p.before = at, found
	return nil
}

func largest(before, now map[int]running, whole time.Duration) []Program {
	type sum struct {
		processes int
		spent     time.Duration
		memory    int64
		isOwn     bool
	}
	sums := map[string]sum{}
	kept := keptBy(now, os.Getpid())
	for id, process := range now {
		one := sums[process.name]
		one.processes++
		one.memory += process.memory
		one.isOwn = one.isOwn || process.isOwn
		if earlier, isKnown := before[id]; isKnown && earlier.started == process.started {
			one.spent += max(0, process.spent-earlier.spent)
		}
		sums[process.name] = one
	}
	programs := make([]Program, 0, len(sums))
	for name, one := range sums {
		programs = append(programs, Program{
			Name: name, Processes: one.processes, Processor: percent(one.spent, whole), Memory: one.memory,
			CanEnd: one.isOwn && !kept.has(name),
		})
	}
	byMemory := func(a, b Program) int { return cmp.Or(cmp.Compare(b.Memory, a.Memory), cmp.Compare(a.Name, b.Name)) }
	slices.SortFunc(programs, byMemory)
	if len(programs) <= mostPrograms {
		return programs
	}
	rest := slices.Clone(programs[mostPrograms:])
	slices.SortStableFunc(rest, func(a, b Program) int { return cmp.Compare(b.Processor, a.Processor) })
	shown := programs[:mostPrograms:mostPrograms]
	for _, busy := range rest[:min(mostPrograms, len(rest))] {
		if busy.Processor > 0 {
			shown = append(shown, busy)
		}
	}
	return shown
}

func programAt(path string) string {
	parts := strings.FieldsFunc(strings.TrimSuffix(path, deleted), func(character rune) bool { return character == '/' })
	for _, part := range parts {
		if name, isBundle := strings.CutSuffix(part, bundle); isBundle && name != "" {
			return name
		}
	}
	for _, part := range slices.Backward(parts) {
		if strings.ContainsFunc(part, unicode.IsLetter) && part != "versions" {
			return part
		}
	}
	return ""
}
