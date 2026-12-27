package seat

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/filelock"
)

type Kind string

const (
	KindApp     Kind = "app"
	KindService Kind = "service"

	serviceLock = "service.lock"
	nodeLock    = "node.lock"
)

var Files = []string{serviceLock, nodeLock, holderFile}

type Holder struct {
	Kind Kind   `json:"kind"`
	Hub  string `json:"hub"`
}

type pace struct {
	look    time.Duration
	retry   time.Duration
	grace   time.Duration
	quiet   time.Duration
	longest time.Duration
	stable  time.Duration
}

var usualPace = pace{
	look:    2 * time.Second,
	retry:   250 * time.Millisecond,
	grace:   time.Second,
	quiet:   8 * time.Second,
	longest: 10 * time.Minute,
	stable:  10 * time.Minute,
}

type Seat struct {
	folder string
	self   Holder
	logger *slog.Logger
	pace   pace
	beside func(ctx context.Context)

	waitsFor *Holder
}

type Work func(ctx context.Context) error

func New(folder string, self Holder, logger *slog.Logger) *Seat {
	return &Seat{folder: folder, self: self, logger: logger, pace: usualPace}
}

func (s *Seat) Beside(work func(ctx context.Context)) {
	s.beside = work
}

func ServiceRuns(folder string) bool {
	return (&Seat{folder: folder}).serviceRuns()
}

func IsTaken(folder string) bool {
	if _, err := os.Stat(filepath.Join(folder, nodeLock)); err != nil {
		return false
	}
	probe, err := (&Seat{folder: folder}).try(nodeLock)
	if err != nil {
		return errors.Is(err, filelock.ErrHeld)
	}
	probe.release()
	return false
}

func (s *Seat) Run(ctx context.Context, work Work) error {
	if s.self.Kind == KindApp {
		return s.runAsApp(ctx, work)
	}
	life, taken := s.take(ctx, serviceLock)
	if !taken {
		return nil
	}
	defer life.release()
	turn, taken := s.take(ctx, nodeLock)
	if !taken {
		return nil
	}
	defer turn.release()
	return s.sit(ctx, work)
}

func (s *Seat) runAsApp(ctx context.Context, work Work) error {
	var quiet time.Duration
	next := s.pace.quiet
	for s.waitForService(ctx, quiet) {
		turn, taken := s.take(ctx, nodeLock)
		if !taken {
			return nil
		}
		started := time.Now()
		gaveWay, err := s.sitUntilServiceComes(ctx, work)
		turn.release()
		if !gaveWay {
			return err
		}
		s.say(serviceLock)
		if clock.AwakeSince(started) >= s.pace.stable {
			next = s.pace.quiet
		}
		quiet, next = next, min(next*2, s.pace.longest)
	}
	return nil
}

func (s *Seat) waitForService(ctx context.Context, quiet time.Duration) bool {
	freeSince := time.Now()
	var end func()
	defer func() {
		if end != nil {
			end()
		}
	}()
	for {
		free := clock.AwakeSince(freeSince)
		switch {
		case s.serviceRuns():
			quiet = max(quiet, s.pace.quiet)
			s.say(serviceLock)
			freeSince = time.Now()
			if end == nil {
				end = s.workBeside(ctx)
			}
		case free >= quiet:
			return ctx.Err() == nil
		case free >= s.pace.quiet:
			s.sayNobody(quiet - free)
		}
		if !wait(ctx, s.pace.look) {
			return false
		}
	}
}

func (s *Seat) workBeside(ctx context.Context) (end func()) {
	if s.beside == nil {
		return func() {}
	}
	ctx, leave := context.WithCancel(ctx)
	var working sync.WaitGroup
	working.Go(func() { s.beside(ctx) })
	return func() {
		leave()
		working.Wait()
	}
}

func (s *Seat) sitUntilServiceComes(ctx context.Context, work Work) (gaveWay bool, err error) {
	if s.serviceRuns() {
		return true, nil
	}
	ctx, leave := context.WithCancel(ctx)
	noticed := make(chan bool, 1)
	go func() {
		defer leave()
		for wait(ctx, s.pace.look) {
			if s.serviceRuns() {
				noticed <- true
				return
			}
		}
		noticed <- false
	}()
	err = s.sit(ctx, work)
	leave()
	if !<-noticed {
		return false, err
	}
	s.logger.Info("the installed node takes over", "error", err)
	return true, nil
}

func (s *Seat) sit(ctx context.Context, work Work) error {
	if s.waitsFor != nil {
		s.waitsFor = nil
		s.logger.Info("this is the node of this computer now")
	}
	if err := s.introduce(); err != nil {
		s.logger.Warn("other nodes of this computer cannot see which one runs", "error", err)
	}
	return work(ctx)
}

func (s *Seat) take(ctx context.Context, name string) (*lock, bool) {
	started := time.Now()
	for ctx.Err() == nil {
		held, err := s.try(name)
		if err == nil {
			return held, true
		}
		if !errors.Is(err, filelock.ErrHeld) {
			s.logger.Warn("this node cannot find out if another one runs here", "error", err)
			return nil, true
		}
		if clock.AwakeSince(started) >= s.pace.grace {
			s.say(name)
		}
		wait(ctx, s.pace.retry)
	}
	return nil, false
}

func (s *Seat) serviceRuns() bool {
	probe, err := s.try(serviceLock)
	if err != nil {
		return errors.Is(err, filelock.ErrHeld)
	}
	probe.release()
	return false
}

func (s *Seat) say(name string) {
	holder := s.holder()
	if name == serviceLock && holder.Kind != KindService {
		holder = Holder{Kind: KindService}
	}
	if s.waitsFor != nil && *s.waitsFor == holder {
		return
	}
	s.waitsFor = &holder
	s.logger.Warn("another node of this computer is running", "holder", holder.Kind, "hub", holder.Hub)
}

func (s *Seat) sayNobody(left time.Duration) {
	var nobody Holder
	if s.waitsFor != nil && *s.waitsFor == nobody {
		return
	}
	s.waitsFor = &nobody
	s.logger.Warn("the hub link is down", "retry", left, "reason", "the installed tsynapse stopped more than once, so this app waits before it takes over")
}

func wait(ctx context.Context, duration time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(duration):
		return true
	}
}
