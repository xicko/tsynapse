package security

import (
	"cmp"
	"context"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/security/store"
)

func (s *Service) NoteOnce(ctx context.Context, happened core.SecurityEvent) (isStored bool) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), noteTimeout)
	defer cancel()
	isOwed, err := s.keepOnce(ctx, happened)
	if err != nil {
		s.dependencies.Logger.Error("note a security event once", "kind", happened.Kind, "device", happened.DeviceID, "error", err)
		return false
	}
	if isOwed {
		s.tellOwed(ctx)
	}
	return true
}

func (s *Service) keepOnce(ctx context.Context, happened core.SecurityEvent) (isOwed bool, err error) {
	happened.At = happened.At.UTC().Truncate(time.Microsecond)
	at, source := []time.Time{happened.At}, cmp.Or(happened.OtherDeviceID, happened.Address)
	known, err := s.queries.ListKnownLogins(ctx, store.ListKnownLoginsParams{DeviceID: happened.DeviceID, Ats: at})
	if err != nil {
		return false, fmt.Errorf("read whether it is noted already: %w", err)
	}
	for _, one := range known {
		if one.Address == source && one.Service == happened.Service {
			return false, nil
		}
	}
	return s.keep(ctx, []core.SecurityEvent{happened}, func(queries *store.Queries) error {
		return queries.RememberLogins(ctx, store.RememberLoginsParams{
			DeviceID: happened.DeviceID, NotedAt: s.dependencies.Now(), Ats: at, Addresses: []string{source}, Services: []string{happened.Service},
		})
	})
}
