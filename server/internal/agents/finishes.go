package agents

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/wording"
)

const shortlyAfter = 2 * time.Minute

type finish struct {
	pushedAt time.Time
	again    bool
}

type finishes struct {
	mutex sync.Mutex
	known map[uuid.UUID]finish
}

func newFinishes() *finishes {
	return &finishes{known: map[uuid.UUID]finish{}}
}

func (f *finishes) waits(sessionID uuid.UUID, now time.Time) bool {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	last, isKnown := f.known[sessionID]
	if isKnown && now.Sub(last.pushedAt) < shortlyAfter {
		f.known[sessionID] = finish{pushedAt: last.pushedAt, again: true}
		return true
	}
	f.known[sessionID] = finish{pushedAt: now}
	return false
}

func (f *finishes) forget(sessionID uuid.UUID) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	delete(f.known, sessionID)
}

func (f *finishes) due(now time.Time) (sessions []uuid.UUID) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	for sessionID, last := range f.known {
		if now.Sub(last.pushedAt) < shortlyAfter {
			continue
		}
		delete(f.known, sessionID)
		if last.again {
			sessions = append(sessions, sessionID)
		}
	}
	return sessions
}

func (f *finishes) keepForLater(sessionID uuid.UUID) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if _, isKnown := f.known[sessionID]; !isKnown {
		f.known[sessionID] = finish{again: true}
	}
}

func (s *Service) tellLaterFinishes(ctx context.Context) error {
	var failures []error
	for _, sessionID := range s.finishes.due(s.now()) {
		session, err := s.find(ctx, sessionID)
		switch {
		case errors.Is(err, errUnknownSession):
		case err != nil:
			s.finishes.keepForLater(sessionID)
			failures = append(failures, fmt.Errorf("tell that session %s finished again: %w", sessionID, err))
		case session.State == stateIdle && session.Continues == "" && session.SeenThrough < session.LastSequence && !s.finishes.waits(sessionID, s.now()):
			s.pushEnding(ctx, session, outcome{text: finishedOutcome}, wording.Text{})
		}
	}
	return errors.Join(failures...)
}
