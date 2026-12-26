package packages

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (s *Service) Run(ctx context.Context) error {
	ticker := time.NewTicker(lookEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			s.readOldLists(ctx)
		}
	}
}

func (s *Service) readOldLists(ctx context.Context) {
	if err := s.queries.ForgetSilent(ctx, s.now().Add(-keptInSilence)); err != nil {
		s.logger.Error("forget the programs of computers that were silent for a year", "error", err)
	}
	fresh, err := s.queries.ListFresh(ctx, s.now().Add(-readAgain))
	if err != nil {
		s.logger.Error("find the computers whose programs were read lately", "error", err)
		return
	}
	for _, nodeID := range s.nodes.WithCapability(nodelink.CapabilityTerminal) {
		if ctx.Err() != nil {
			return
		}
		if slices.Contains(fresh, nodeID) || s.failedLately(nodeID) {
			continue
		}
		if _, err := s.read(ctx, nodeID); err != nil {
			s.putOff(ctx, nodeID, err)
		}
	}
}

func (s *Service) freshOnes(ctx context.Context) ([]string, error) {
	rows, err := s.queries.ListReadSince(ctx, s.now().Add(-readAgain))
	if err != nil {
		return nil, err
	}
	fresh := []string{}
	for _, row := range rows {
		var lists []PackageList
		if err := json.Unmarshal(row.Lists, &lists); err != nil {
			return nil, fmt.Errorf("decode the programs of a computer: %w", err)
		}
		lacksOne := slices.ContainsFunc(lists, func(list PackageList) bool { return list.isUnanswered(row.ReadAt) })
		if !lacksOne || s.now().Sub(row.ReadAt) < tryAgain {
			fresh = append(fresh, row.NodeID)
		}
	}
	return fresh, nil
}

func (l PackageList) isUnanswered(readAt time.Time) bool {
	if l.Problem == "" || l.Problem == isGone {
		return false
	}
	return len(l.Packages) == 0 || l.ReadAt.Before(readAt)
}

func (s *Service) failedLately(nodeID string) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	failedAt, hasFailed := s.failed[nodeID]
	return hasFailed && s.now().Sub(failedAt) < tryAgain
}

func (s *Service) putOff(ctx context.Context, nodeID string, reason error) {
	if ctx.Err() != nil || errors.Is(reason, nodelink.ErrDisconnected) || nodelink.HasCode(reason, nodelink.CodeUnknownMethod) {
		return
	}
	s.logger.Warn("a computer did not tell its programs", "node", nodeID, "error", reason)
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.failed[nodeID] = s.now()
}
