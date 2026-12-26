package packages

import (
	"context"
	"errors"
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
