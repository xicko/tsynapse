package tags

import (
	"context"
	"fmt"

	"github.com/xicko/tsynapse/server/internal/core"
)

const mostNames = 100

func (s *Service) Names(ctx context.Context) ([]core.Named, error) {
	rows, err := s.queries.ListTagNames(ctx, mostNames)
	if err != nil {
		return nil, fmt.Errorf("list the names of tags: %w", err)
	}
	names := make([]core.Named, len(rows))
	for place, row := range rows {
		names[place] = core.Named{ID: row.ID.String(), Name: row.Name}
	}
	return names, nil
}
