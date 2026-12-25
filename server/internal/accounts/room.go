package accounts

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	roomTimeout = 10 * time.Second
	mostUsed    = 80
	ofOneModel  = ", "
)

func (s *Service) WithRoom(ctx context.Context) ([]core.AgentPlace, error) {
	asking, cancel := context.WithTimeout(ctx, roomTimeout)
	defer cancel()
	answered, _, err := s.askAll(asking)
	if err != nil {
		return nil, fmt.Errorf("read the limits of agents: %w", err)
	}
	known, err := s.answer(ctx, nil)
	if err != nil {
		return nil, err
	}
	type candidate struct {
		core.AgentPlace
		used float64
	}
	var found []candidate
	for _, account := range known.Body.Items {
		used, isKnown := account.used(s.now())
		if !isKnown || used > mostUsed {
			continue
		}
		for _, place := range account.Places {
			if place.State == nodelink.AgentAccountRead && slices.Contains(answered, place.NodeID) {
				found = append(found, candidate{AgentPlace: core.AgentPlace{NodeID: place.NodeID, Provider: place.Provider}, used: used})
			}
		}
	}
	slices.SortStableFunc(found, func(one, other candidate) int { return cmp.Compare(one.used, other.used) })
	places := make([]core.AgentPlace, 0, len(found))
	for _, one := range found {
		places = append(places, one.AgentPlace)
	}
	return places, nil
}

func (a AgentAccount) used(now time.Time) (most float64, isKnown bool) {
	for _, limit := range a.Limits {
		if strings.Contains(limit.Name, ofOneModel) {
			continue
		}
		isKnown = true
		if limit.ResetsAt == nil || limit.ResetsAt.After(now) {
			most = max(most, limit.Used)
		}
	}
	return most, isKnown
}
