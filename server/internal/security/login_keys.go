package security

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/security/store"
)

const keysStoredEvery = 24 * time.Hour

var fingerprint = regexp.MustCompile(`^SHA256:[A-Za-z0-9+/]{43}$`)

type heardKeys struct {
	fingerprints []string
	at           time.Time
}

type keyHolder struct {
	deviceID string
	isFirst  bool
}

func (s *Service) keepKeys(ctx context.Context, nodeID string, told []string) error {
	if told == nil {
		return nil
	}
	fingerprints := slices.DeleteFunc(slices.Clone(told[:min(len(told), nodelink.MostLoginKeys)]), func(one string) bool { return !fingerprint.MatchString(one) })
	slices.Sort(fingerprints)
	fingerprints = slices.Compact(fingerprints)
	now := s.dependencies.Now()
	s.seeing.Lock()
	before, isKnown := s.keys[nodeID]
	s.seeing.Unlock()
	if isKnown && slices.Equal(before.fingerprints, fingerprints) && now.Sub(before.at) < keysStoredEvery {
		return nil
	}
	err := pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		if err := queries.StoreLoginKeys(ctx, store.StoreLoginKeysParams{DeviceID: nodeID, Fingerprints: fingerprints, HeardAt: now}); err != nil {
			return fmt.Errorf("store the keys of a computer: %w", err)
		}
		if err := queries.ForgetOtherLoginKeys(ctx, store.ForgetOtherLoginKeysParams{DeviceID: nodeID, Fingerprints: fingerprints}); err != nil {
			return fmt.Errorf("forget the keys that a computer no longer has: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.seeing.Lock()
	defer s.seeing.Unlock()
	s.keys[nodeID] = heardKeys{fingerprints: fingerprints, at: now}
	return nil
}

func (s *Service) holderOf(ctx context.Context, made attempt) (keyHolder, error) {
	if made.failures > 0 || !fingerprint.MatchString(made.key) {
		return keyHolder{}, nil
	}
	holders, err := s.queries.ListHoldersOfKey(ctx, made.key)
	if err != nil {
		return keyHolder{}, fmt.Errorf("read which computers have a key: %w", err)
	}
	for _, holder := range holders {
		isThere, err := s.dependencies.Places.ReachesFrom(ctx, holder.DeviceID, made.address, made.at)
		if err != nil {
			return keyHolder{}, err
		}
		if isThere {
			return keyHolder{deviceID: holder.DeviceID, isFirst: holder.UsedAt == nil}, nil
		}
	}
	return keyHolder{}, nil
}
