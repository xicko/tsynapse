package agents

import (
	"context"
	"fmt"
	"slices"
	"time"
)

const startsAgainAfter = 10 * time.Minute

func (s *Service) withoutFailing(ctx context.Context, able []crewComputer, refusals []string) (left []crewComputer, all []string, err error) {
	failing, err := s.queries.ListNodesWhereWorkersFail(ctx, s.now().Add(-startsAgainAfter))
	if err != nil {
		return nil, nil, fmt.Errorf("find the computers where no worker starts: %w", err)
	}
	for _, computer := range able {
		if slices.Contains(failing, computer.nodeID) {
			refusals = append(refusals, "A worker just failed on "+computer.name+".")
			continue
		}
		left = append(left, computer)
	}
	if len(left) == 0 {
		return able, refusals, nil
	}
	return left, refusals, nil
}
