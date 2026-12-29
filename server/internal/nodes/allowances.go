package nodes

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func (s *Service) Allowances(ctx context.Context) ([]wording.Text, error) {
	listed, err := s.list(ctx, nil)
	if err != nil {
		return nil, err
	}
	var allowed []wording.Text
	for _, node := range listed.Body.Items {
		var given []wording.Text
		for _, trust := range node.Trust.Given {
			given = append(given, permissions[nodelink.Capability(trust.Capability)])
		}
		if len(given) > 0 {
			allowed = append(allowed, wording.Say("%s may %s.", node.DisplayName, wording.Listed(given)))
		}
	}
	return allowed, nil
}
