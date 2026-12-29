//go:build darwin || linux

package throttle

import (
	"context"
	"log/slog"
	"slices"
	"sync"
	"syscall"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	turnLength  = 100 * time.Millisecond
	pauseLook   = time.Second
	lowPriority = 10
)

type turns struct {
	logger *slog.Logger

	mutex   sync.Mutex
	percent int
	seats   map[*turnSeat]struct{}
	books   ledger
	settled time.Time
	running bool
	wake    chan struct{}
}

type turnSeat struct {
	turns   *turns
	project string
	tree    *processes.Tree
	used    time.Duration
	isHeld  bool
	stopped map[processes.Member]struct{}
}

func InTurns(logger *slog.Logger) *Throttle {
	return with(logger, func() (first, spare way) { return newTurns(logger), nil })
}

func newTurns(logger *slog.Logger) *turns {
	return &turns{logger: logger, percent: Unlimited, seats: map[*turnSeat]struct{}{}, wake: make(chan struct{}, 1)}
}

func (t *turns) isApproximate() bool { return true }

func (t *turns) enter(_ context.Context, project, _ string, process int) (seat, error) {
	if err := syscall.Setpriority(syscall.PRIO_PGRP, process, lowPriority); err != nil {
		t.logger.Debug("an agent keeps its usual priority", "error", err)
	}
	return &turnSeat{turns: t, project: project, stopped: map[processes.Member]struct{}{}}, nil
}

func (t *turns) limit(_ context.Context, percent int) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.percent = percent
	t.begin()
	return nil
}

func (s *turnSeat) follow(tree *processes.Tree) {
	s.turns.mutex.Lock()
	defer s.turns.mutex.Unlock()
	s.tree = tree
	if seen, err := processes.Look(); err == nil {
		s.spend(seen)
	}
	s.turns.seats[s] = struct{}{}
	s.turns.begin()
}

func (s *turnSeat) hold() {
	s.turns.mutex.Lock()
	defer s.turns.mutex.Unlock()
	s.isHeld = true
	if seen, err := processes.Look(); err == nil {
		s.stop(seen)
	}
	s.turns.begin()
}

func (s *turnSeat) release() {
	s.turns.mutex.Lock()
	defer s.turns.mutex.Unlock()
	s.isHeld = false
	s.resume()
}

func (s *turnSeat) leave() {
	s.turns.mutex.Lock()
	defer s.turns.mutex.Unlock()
	delete(s.turns.seats, s)
	s.resume()
}

func (s *turnSeat) spend(seen processes.Snapshot) time.Duration {
	total := s.tree.Measure(seen).Processor
	spent := max(0, total-s.used)
	s.used = total
	return spent
}

func (s *turnSeat) stop(seen processes.Snapshot) {
	if s.tree == nil {
		return
	}
	for _, member := range s.tree.Members(seen) {
		if !member.IsStopped() && syscall.Kill(member.ID, syscall.SIGSTOP) == nil {
			s.stopped[member] = struct{}{}
		}
	}
}

func (s *turnSeat) resume() {
	if len(s.stopped) == 0 {
		return
	}
	if seen, err := processes.Look(); err == nil {
		for _, member := range slices.Backward(s.tree.Members(seen)) {
			s.goesOn(member)
		}
	}
	for member := range s.stopped {
		s.goesOn(member)
	}
}

func (s *turnSeat) goesOn(member processes.Member) {
	if _, isStopped := s.stopped[member]; isStopped && processes.Process(member).Runs() {
		_ = syscall.Kill(member.ID, syscall.SIGCONT)
	}
	delete(s.stopped, member)
}

func (t *turns) begin() {
	if !t.running && t.pace() > 0 {
		t.running, t.settled = true, time.Time{}
		go t.run()
		return
	}
	poke.Send(t.wake)
}

func (t *turns) pace() time.Duration {
	pace := time.Duration(0)
	for one := range t.seats {
		switch {
		case one.isHeld:
			pace = max(pace, pauseLook)
		case t.percent < Unlimited:
			return turnLength
		}
	}
	return pace
}

func (t *turns) run() {
	for {
		t.mutex.Lock()
		pace := t.pace()
		if pace == 0 {
			t.running = false
			for one := range t.seats {
				one.resume()
			}
			t.mutex.Unlock()
			return
		}
		t.mutex.Unlock()
		select {
		case <-time.After(pace):
		case <-t.wake:
			time.Sleep(turnLength / 10)
		}
		t.take(time.Now())
	}
}

func (t *turns) take(now time.Time) {
	seen, err := processes.Look()
	if err != nil {
		t.logger.Debug("a turn is left out", "error", err)
		return
	}
	t.mutex.Lock()
	defer t.mutex.Unlock()
	used := map[string]time.Duration{}
	for one := range t.seats {
		used[one.project] += one.spend(seen)
	}
	if elapsed := now.Sub(t.settled); !t.settled.IsZero() && elapsed > 0 {
		t.books.settle(float64(processes.Processors()*t.percent)/Unlimited, elapsed, used)
	}
	t.settled = now
	for one := range t.seats {
		if one.isHeld || t.percent < Unlimited && t.books.mustWait(one.project) {
			one.stop(seen)
		} else {
			one.resume()
		}
	}
}
