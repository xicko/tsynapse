package notifications

import (
	"context"
	"fmt"
	"time"
)

func (s *Service) LastReports(ctx context.Context) (map[string]time.Time, error) {
	senders, err := s.queries.ListNotificationSenders(ctx)
	if err != nil {
		return nil, fmt.Errorf("read when devices reported their notifications: %w", err)
	}
	reports := make(map[string]time.Time, len(senders))
	for _, sender := range senders {
		reports[sender.DeviceID] = sender.LastHeardAt
	}
	return reports, nil
}
