package lookout

import (
	"context"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	unwatchedKind  = "hub-unwatched"
	unwatchedAfter = time.Hour
)

func (s *Service) Checks() []core.Check {
	return []core.Check{{Kind: unwatchedKind, Label: wording.Say("No computer watches over the hub"), Look: s.lookAtWatch}}
}

func (s *Service) lookAtWatch(ctx context.Context) ([]core.Finding, error) {
	row, err := s.queries.GetLookout(ctx)
	if err != nil {
		return nil, fmt.Errorf("read who watches over the hub: %w", err)
	}
	isWatched := s.isWatched()
	s.mutex.Lock()
	defer s.mutex.Unlock()
	finding := core.Finding{Over: wording.Say("A computer watches over the hub again.")}
	if s.unwatched.For("", row.Enabled && !isWatched, s.dependencies.Now()) >= unwatchedAfter {
		finding.Level, finding.Sure = 1, true
		finding.Title = wording.Say("No computer watches over the hub")
		finding.Detail = wording.Known(s.shown.problem)
		finding.Action = wording.Say("Choose another one under Settings > Messages, or turn it off there.")
	}
	return []core.Finding{finding}, nil
}
