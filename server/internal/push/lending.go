package push

import (
	"context"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/push/store"
)

func (s *Service) LendAccess(ctx context.Context) (nodelink.Lookout, error) {
	if s.dependencies.Config.FCMCredentialsFile == "" {
		return nodelink.Lookout{}, core.ErrNoPushKey
	}
	sender := s.fcm.Load()
	if sender == nil {
		return nodelink.Lookout{}, core.ErrTooEarly
	}
	rows, err := s.queries.ListPushTokens(ctx, store.ListPushTokensParams{Providers: []string{providerFCM}})
	if err != nil {
		return nodelink.Lookout{}, fmt.Errorf("read which phones take messages: %w", err)
	}
	lent := nodelink.Lookout{Project: sender.project}
	for _, row := range rows {
		if row.Accepts == acceptsData && len(row.SealKey) > 0 {
			lent.Phones = append(lent.Phones, nodelink.LookoutPhone{DeviceID: row.DeviceID, Address: nodelink.Secret(row.Token)})
		}
	}
	if len(lent.Phones) == 0 {
		return nodelink.Lookout{}, core.ErrNoSealedPhones
	}
	access, err := sender.newAccess().Token()
	if err != nil {
		return nodelink.Lookout{}, signInFailure(err)
	}
	lent.Access = nodelink.Secret(access.AccessToken)
	lent.LastsSeconds = int64(clock.Until(access.Expiry) / time.Second)
	return lent, nil
}
