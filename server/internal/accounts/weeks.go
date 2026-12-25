package accounts

import (
	"context"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	wholeWeek = "7 days"
	week      = 7 * 24 * time.Hour
)

func (s *Service) WeeksBegan(ctx context.Context) (map[core.AgentPlace]time.Time, error) {
	known, err := s.answer(ctx, nil)
	if err != nil {
		return nil, err
	}
	began := map[core.AgentPlace]time.Time{}
	for _, account := range known.Body.Items {
		at, isKnown := account.weekBegan(s.now())
		if !isKnown {
			continue
		}
		for _, place := range account.Places {
			began[core.AgentPlace{NodeID: place.NodeID, Provider: place.Provider}] = at
		}
	}
	return began, nil
}

func (a AgentAccount) weekBegan(now time.Time) (time.Time, bool) {
	for _, limit := range a.Limits {
		if limit.Name != wholeWeek || limit.ResetsAt == nil {
			continue
		}
		began := limit.ResetsAt.Add(-week)
		if past := now.Sub(began); past >= week {
			began = began.Add(past.Truncate(week))
		}
		return began, !began.After(now)
	}
	return time.Time{}, false
}
