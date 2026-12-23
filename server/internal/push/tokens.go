package push

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/push/store"
)

func (s *Service) saveToken(ctx context.Context, saved store.SavePushTokenParams) error {
	err := pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		if err := queries.LockPushTokens(ctx); err != nil {
			return err
		}
		released := store.ReleasePushTokenParams{Provider: saved.Provider, Token: saved.Token, DeviceID: saved.DeviceID}
		if err := queries.ReleasePushToken(ctx, released); err != nil {
			return err
		}
		return queries.SavePushToken(ctx, saved)
	})
	if err != nil {
		return fmt.Errorf("store a push token: %w", err)
	}
	return nil
}
