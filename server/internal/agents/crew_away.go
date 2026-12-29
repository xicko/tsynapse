package agents

import (
	"context"
	"strings"

	"github.com/xicko/tsynapse/server/internal/agents/store"
)

func isBusyWorker(worker store.AgentSession) bool {
	return worker.State == stateStarting || worker.State == stateWorking
}

func (s *Service) awaySays(nodeID string) string {
	away := "is not connected"
	if known := s.presences.of(nodeID); !known.linked && !known.since.IsZero() {
		away = "has not been connected for about " + roughly(s.now().Sub(known.since)).String()
	}
	return "cannot go on now, because its computer " + away + ", and continues by itself when it is back"
}

func (s *Service) workersAway(ctx context.Context, project store.AgentProject) (away []string, isAnyHere bool, err error) {
	workers, err := s.workersOf(ctx, project)
	if err != nil {
		return nil, false, err
	}
	for _, worker := range workers {
		queued, err := s.queuedFor(ctx, worker.ID)
		if err != nil {
			return nil, false, err
		}
		switch {
		case !isBusyWorker(worker) && len(queued) == 0:
		case s.isLinked(worker.NodeID):
			isAnyHere = true
		default:
			away = append(away, s.named(worker, s.computer(ctx, worker.NodeID)))
		}
	}
	return away, isAnyHere, nil
}

func awaySays(away []string) string {
	if len(away) == 0 {
		return ""
	}
	return " Not connected now, so nothing happens there until the computer is back: " + strings.Join(away, ", ") + "."
}
