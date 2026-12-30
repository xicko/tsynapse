package leftovers

import (
	"context"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const weighAgainAfter = time.Hour

type weighed struct {
	Weight

	at time.Time
}

type Scales struct {
	mutex      sync.Mutex
	known      map[string]weighed
	isAtWork   bool
	isMeasured bool
	stop       context.CancelFunc
	isClosed   bool
}

func (s *Scales) Of(loads []Load) (weights map[string]Weight, isWeighing bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	maps.DeleteFunc(s.known, func(folder string, _ weighed) bool {
		return !slices.ContainsFunc(loads, func(load Load) bool { return load.Folder == folder })
	})
	weights = map[string]Weight{}
	var wanted []Load
	for _, load := range loads {
		known, isKnown := s.known[load.Folder]
		if isKnown {
			weights[load.Folder] = known.Weight
		}
		if !isKnown || clock.Since(known.at) > weighAgainAfter {
			wanted = append(wanted, load)
		}
	}
	if len(wanted) > 0 && !s.isAtWork && !s.isClosed {
		ctx, stop := context.WithCancel(context.Background())
		s.isAtWork, s.stop = true, stop
		go s.weigh(ctx, wanted)
	}
	return weights, s.isAtWork && !s.isMeasured
}

func (s *Scales) weigh(ctx context.Context, loads []Load) {
	defer func() {
		s.mutex.Lock()
		defer s.mutex.Unlock()
		s.stop()
		s.isAtWork = false
	}()
	for _, load := range loads {
		weight, err := weigh(ctx, load)
		if err != nil {
			return
		}
		s.keep(load.Folder, weight)
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.isMeasured = true
}

func (s *Scales) keep(folder string, weight Weight) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.known == nil {
		s.known = map[string]weighed{}
	}
	s.known[folder] = weighed{Weight: weight, at: time.Now()}
}

func (s *Scales) Forget(folder string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	delete(s.known, folder)
}

func (s *Scales) Close() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.isClosed = true
	if s.isAtWork {
		s.stop()
	}
}
