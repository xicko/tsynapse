package lookout

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/lookout/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	lookInterval = time.Minute
	lendEvery    = 25 * time.Minute
	lendWithin   = 30 * time.Second
	tellWithin   = 5 * time.Second
	partWithin   = 2 * time.Second
	waitsFor     = 10 * time.Minute
	searchEvery  = 10 * time.Minute
	whileOff     = 24 * time.Hour

	entrustAction = "lookout.entrust"
	nobody        = "nobody"
)

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	lender       core.AccessLender
	steady       core.SteadyComputers
	givers       core.Givers
	changed      chan struct{}

	handing sync.Mutex

	mutex     sync.Mutex
	newcomers map[string]bool
	unable    map[string]bool
	lent      lent
	shown     shown
	restsTill time.Time
	missing   core.Lasting
	unwatched core.Lasting
}

type shown struct {
	watcher   string
	problem   string
	isWatched bool
}

type lent struct {
	to string
	at time.Time
}

func New(dependencies core.Dependencies, lender core.AccessLender, steady core.SteadyComputers) *Service {
	return &Service{
		dependencies: dependencies,
		queries:      store.New(dependencies.Database),
		lender:       lender,
		steady:       steady,
		changed:      make(chan struct{}, 1),
		newcomers:    map[string]bool{},
		unable:       map[string]bool{},
	}
}

func (s *Service) UseGivers(givers core.Givers) {
	s.givers = givers
}

func (s *Service) NodeChanged(_ context.Context, nodeID string, _ []nodelink.Capability) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.newcomers[nodeID] = true
	delete(s.unable, nodeID)
	s.lookSoon()
}

func (s *Service) lookSoon() {
	poke.Send(s.changed)
}

func (s *Service) Run(ctx context.Context) error {
	ticker := time.NewTicker(lookInterval)
	defer ticker.Stop()
	for {
		if err := s.look(ctx); err != nil && ctx.Err() == nil {
			s.dependencies.Logger.Error("look who watches over the hub", "error", err)
		}
		select {
		case <-ctx.Done():
			s.sayThatTheHubLeaves(ctx)
			return nil
		case <-s.changed:
		case <-ticker.C:
			if s.isWatched() || s.rests() {
				continue
			}
		}
	}
}

func (s *Service) isWatched() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.lent.to != "" && len(s.newcomers) == 0 && s.isLinked(s.lent.to) && s.dependencies.Now().Sub(s.lent.at) < lendEvery
}

func (s *Service) rests() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.dependencies.Now().Before(s.restsTill)
}

func (s *Service) restFor(pause time.Duration) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.restsTill = s.dependencies.Now().Add(pause)
}

func (s *Service) isLinked(deviceID string) bool {
	return slices.Contains(s.dependencies.Nodes.NodeIDs(), deviceID)
}

func (s *Service) look(ctx context.Context) error {
	row, err := s.queries.GetLookout(ctx)
	if err != nil {
		return fmt.Errorf("read who watches over the hub: %w", err)
	}
	if !row.Enabled {
		s.release(ctx, "")
		s.note("", "")
		s.restFor(whileOff)
		return nil
	}
	wanted, problem, err := s.choose(ctx, row)
	if errors.Is(err, core.ErrTooEarly) {
		return nil
	}
	if err != nil {
		return err
	}
	before := valueOf(row.EntrustedID)
	if wanted != before {
		isEntrusted, err := s.entrust(ctx, row, wanted)
		if err != nil || !isEntrusted {
			return err
		}
	}
	s.release(ctx, wanted, before)
	switch {
	case wanted == "":
		s.restFor(searchEvery)
	case s.isLinked(wanted) && !s.isWatched():
		problem = s.lend(ctx, wanted)
	}
	s.note(wanted, problem)
	return nil
}

func valueOf(text *string) string {
	if text == nil {
		return ""
	}
	return *text
}

func (s *Service) entrust(ctx context.Context, row store.Lookout, deviceID string) (bool, error) {
	var to *string
	if deviceID != "" {
		to = &deviceID
	}
	changed, err := s.queries.Entrust(ctx, store.EntrustParams{EntrustedID: to, ChosenID: row.ChosenID})
	if err != nil {
		return false, fmt.Errorf("store who watches over the hub: %w", err)
	}
	if changed == 0 {
		s.lookSoon()
		return false, nil
	}
	s.record(ctx, entrustAction, deviceID, core.Succeeded)
	return true, nil
}

func (s *Service) record(ctx context.Context, action, deviceID string, outcome core.Outcome) {
	target := deviceID
	if target == "" {
		target = nobody
	}
	if err := s.dependencies.Audit.Record(context.WithoutCancel(ctx), action, target, outcome); err != nil {
		s.dependencies.Logger.Error("record who watches over the hub", "error", err)
	}
}

func (s *Service) note(watcher, problem string) {
	now := shown{watcher: watcher, problem: problem, isWatched: s.isWatched()}
	s.mutex.Lock()
	isNews := s.shown != now
	s.shown = now
	s.mutex.Unlock()
	if isNews {
		s.dependencies.Events.Publish(events.SettingsUpdated, nil)
	}
}

func (s *Service) release(ctx context.Context, except string, before ...string) {
	s.mutex.Lock()
	others := slices.DeleteFunc(before, func(deviceID string) bool { return deviceID == "" || deviceID == except })
	for deviceID := range s.newcomers {
		if deviceID != except {
			others = append(others, deviceID)
			delete(s.newcomers, deviceID)
		}
	}
	if s.lent.to != "" && s.lent.to != except {
		others = append(others, s.lent.to)
		s.lent = lent{}
	}
	s.mutex.Unlock()
	slices.Sort(others)
	for _, deviceID := range slices.Compact(others) {
		s.takeBack(ctx, deviceID)
	}
}

func (s *Service) takeBack(ctx context.Context, deviceID string) {
	ctx, cancel := context.WithTimeout(ctx, tellWithin)
	defer cancel()
	err := s.dependencies.Nodes.Call(ctx, deviceID, nodelink.MethodLookout, nodelink.Lookout{}, nil)
	if err == nil || nodelink.HasCode(err, nodelink.CodeUnknownMethod) || errors.Is(err, nodelink.ErrDisconnected) {
		return
	}
	s.dependencies.Logger.Info("a computer does not hear that it no longer watches over the hub", "device", deviceID, "error", err)
}

func (s *Service) lend(ctx context.Context, deviceID string) (problem string) {
	ctx, cancel := context.WithTimeout(ctx, lendWithin)
	defer cancel()
	access, err := s.lender.LendAccess(ctx)
	switch {
	case errors.Is(err, core.ErrNoPushKey):
		return "The hub has no Firebase key yet, so no computer can send a message in its place."
	case errors.Is(err, core.ErrNoSealedPhones):
		return "No phone has the new version of the app yet. Open the app on an Android phone once."
	case errors.Is(err, core.ErrTooEarly):
		return ""
	case err != nil:
		s.dependencies.Logger.Warn("ask google for access for the computer that watches over the hub", "error", err)
		return "The hub does not reach Google. It tries again by itself."
	}
	s.handing.Lock()
	defer s.handing.Unlock()
	row, err := s.queries.GetLookout(ctx)
	if err != nil || valueOf(row.EntrustedID) != deviceID {
		s.lookSoon()
		return ""
	}
	s.greeted(deviceID)
	err = s.dependencies.Nodes.Call(ctx, deviceID, nodelink.MethodLookout, access, nil)
	s.mutex.Lock()
	defer s.mutex.Unlock()
	switch {
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		s.unable[deviceID] = true
		s.lookSoon()
		return isTooOld
	case err != nil:
		s.dependencies.Logger.Warn("hand over to the computer that watches over the hub", "device", deviceID, "error", err)
		return "The computer did not take it. The hub tries again by itself."
	}
	s.lent = lent{to: deviceID, at: s.dependencies.Now()}
	return ""
}

func (s *Service) greeted(deviceID string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	delete(s.newcomers, deviceID)
	s.lent = lent{}
}

func (s *Service) sayThatTheHubLeaves(ctx context.Context) {
	s.mutex.Lock()
	to := s.lent.to
	s.mutex.Unlock()
	if to == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), partWithin)
	defer cancel()
	if err := s.dependencies.Nodes.Call(ctx, to, nodelink.MethodHubLeaves, struct{}{}, nil); err != nil {
		s.dependencies.Logger.Info("the computer that watches over the hub did not hear that it stops", "device", to, "error", err)
	}
}
