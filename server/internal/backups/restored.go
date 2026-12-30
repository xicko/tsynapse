package backups

import (
	"context"
	"fmt"
	"slices"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const restoredKind = "restored"

func (s *Service) UseAllowances(allowances ...core.Allowances) {
	s.allowances = allowances
}

func (s *Service) lookAtRestored(ctx context.Context) ([]core.Finding, error) {
	restored, err := s.queries.GetRestored(ctx)
	if err != nil {
		return nil, fmt.Errorf("read when the hub was restored: %w", err)
	}
	if restored.RestoredAt == nil || restored.RestoredFrom == nil {
		return []core.Finding{{Subject: hubSubject}}, nil
	}
	zone, err := loadZone(restored.TimeZone)
	if err != nil {
		return nil, err
	}
	var allowed []wording.Text
	for _, one := range s.allowances {
		more, err := one.Allowances(ctx)
		if err != nil {
			return nil, fmt.Errorf("list what is allowed since the restore: %w", err)
		}
		allowed = slices.Concat(allowed, more)
	}
	action := wording.Say("Something may be allowed again that you had taken back since then. Check these devices.")
	if len(allowed) == 0 {
		action = wording.Say("Allow again what you still need.")
	}
	allowed = append(allowed, wording.Say("Saved commands wait for a new yes, and commands that agents could always run and workers on other computers ask again."))
	return []core.Finding{{
		Subject: hubSubject, Level: 1, Sure: true,
		Title:  wording.Say("The hub was restored from the backup of %s", wording.OnDay(restored.RestoredFrom.In(zone), "15:04")),
		Detail: wording.Join(allowed, " "),
		Action: action,
	}}, nil
}

func (s *Service) settleRestored(ctx context.Context) error {
	if err := s.queries.SettleRestored(ctx); err != nil {
		return fmt.Errorf("note that somebody looked at what is allowed: %w", err)
	}
	return nil
}
