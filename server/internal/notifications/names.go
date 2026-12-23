package notifications

import (
	"context"
	"fmt"
)

func (s *Service) NamesOf(ctx context.Context, appIDs []string) (map[string]string, error) {
	rows, err := s.queries.NameApps(ctx, appIDs)
	if err != nil {
		return nil, fmt.Errorf("read the names of apps: %w", err)
	}
	names := map[string]string{}
	for _, row := range rows {
		if row.AppName != "" {
			names[row.AppID] = row.AppName
		}
	}
	return names, nil
}
