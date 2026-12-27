package load

import (
	"context"
	"fmt"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
)

func (s *Service) PauseAgents(ctx context.Context) error {
	return problemsOf(s.pauseAll(ctx, nil))
}

func (s *Service) ResumeAgents(ctx context.Context) error {
	return problemsOf(s.resumeAll(ctx, nil))
}

func problemsOf(changed *core.Output[ChangedAgentLoadLimitList], err error) error {
	if err != nil {
		return err
	}
	var refused int
	for _, limit := range changed.Body.Items {
		if limit.Problem != "" {
			refused++
		}
	}
	if refused > 0 {
		return huma.Error409Conflict(fmt.Sprintf("%d of %d computers did not do it", refused, len(changed.Body.Items)))
	}
	return nil
}
