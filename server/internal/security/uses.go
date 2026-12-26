package security

import (
	"context"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
)

const besideTimeout = 30 * time.Second

func (s *Service) NoteUse(ctx context.Context, kind core.SecurityKind, deviceID string) {
	use := core.UseOf(ctx, kind, deviceID)
	use.At = s.dependencies.Now()
	ctx = context.WithoutCancel(ctx)
	if !s.beside(func() { s.noteWithin(ctx, besideTimeout, use) }) {
		s.Note(ctx, use)
	}
}

func (s *Service) beside(note func()) (isNoting bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.isEnding {
		return false
	}
	s.noting.Go(note)
	return true
}

func (s *Service) finishNoting() {
	s.mutex.Lock()
	s.isEnding = true
	s.mutex.Unlock()
	s.noting.Wait()
}
