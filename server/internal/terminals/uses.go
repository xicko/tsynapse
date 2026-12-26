package terminals

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func deviceOf(ctx context.Context) string {
	caller, _ := identity.FromContext(ctx)
	return caller.DeviceID
}

func (s *Service) noteUse(ctx context.Context, at place) {
	_, target := at.audited()
	s.dependencies.Security.Note(ctx, core.UseOf(ctx, at.use(), target))
}

func (s *Service) noteGuest(ctx context.Context, at place) {
	_, target := at.audited()
	s.record(ctx, at.joining(), target, core.Succeeded)
	s.noteUse(ctx, at)
}
