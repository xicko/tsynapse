package testphones

import (
	"context"
	"fmt"

	"github.com/xicko/tsynapse/server/internal/wording"
)

func (s *Service) Allowances(ctx context.Context) ([]wording.Text, error) {
	phones, err := s.queries.ListTestPhones(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the phones for tests: %w", err)
	}
	if len(phones) == 0 {
		return nil, nil
	}
	names := make([]wording.Text, 0, len(phones))
	for _, phone := range phones {
		names = append(names, wording.AsIs(s.nameOf(ctx, phone.DeviceID)))
	}
	return []wording.Text{wording.Say("Agents may use %s for tests.", wording.Listed(names))}, nil
}
