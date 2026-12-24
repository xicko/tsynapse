package devices

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
)

const (
	wakeCheckInterval = 5 * time.Second
	wakeRepeats       = time.Minute
	wakePatience      = 3 * time.Minute
	wakeShown         = time.Hour
)

func (s *Service) waitForSync(ctx context.Context) {
	next := time.After(s.interval)
	for {
		var check <-chan time.Time
		if s.hasOpenWakes(ctx) {
			check = time.After(s.wakeInterval)
		}
		select {
		case <-ctx.Done():
			return
		case <-next:
			return
		case <-s.wakeStarted:
		case <-check:
			if err := s.followWakes(ctx); err != nil && ctx.Err() == nil {
				s.dependencies.Logger.Warn("follow a wake", "error", err)
			}
		}
	}
}

func (s *Service) hasOpenWakes(ctx context.Context) bool {
	open, err := s.queries.ListOpenWakes(ctx)
	return err == nil && len(open) > 0
}

func (s *Service) followWakes(ctx context.Context) error {
	open, err := s.queries.ListOpenWakes(ctx)
	if err != nil {
		return fmt.Errorf("read the open wakes: %w", err)
	}
	observed, err := s.observe(ctx)
	if err != nil {
		return err
	}
	s.noteReturns(observed)
	arrived := slices.ContainsFunc(open, func(attempt store.DeviceWake) bool { return s.isAwake(observed, attempt.DeviceID) })
	if arrived {
		if err := s.keep(ctx, observed); err != nil {
			return err
		}
	}
	for _, attempt := range open {
		if err := s.followWake(ctx, attempt, s.isAwake(observed, attempt.DeviceID)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) isAwake(observed []store.Device, deviceID string) bool {
	return !s.power.isGone(deviceID) && slices.ContainsFunc(observed, func(device store.Device) bool { return device.ID == deviceID && device.Online })
}

func (s *Service) followWake(ctx context.Context, attempt store.DeviceWake, online bool) error {
	now := s.dependencies.Now()
	age := now.Sub(attempt.AttemptedAt)
	if !online && age >= 0 && age < wakePatience {
		if age < wakeRepeats {
			return s.repeatWake(ctx, attempt)
		}
		return nil
	}
	finished, err := s.queries.FinishWake(ctx, store.FinishWakeParams{
		DeviceID:    attempt.DeviceID,
		AttemptedAt: attempt.AttemptedAt,
		FinishedAt:  now,
		CameOnline:  online,
	})
	if err != nil {
		return fmt.Errorf("finish a wake: %w", err)
	}
	if finished > 0 {
		s.publishUpdate(attempt.DeviceID)
	}
	return nil
}

func (s *Service) repeatWake(ctx context.Context, attempt store.DeviceWake) error {
	row, err := s.find(ctx, attempt.DeviceID)
	if errors.Is(err, core.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	plan, _, err := s.planWake(ctx, row)
	if err != nil {
		s.dependencies.Logger.Debug("a wake is not repeated", "device", attempt.DeviceID, "reason", err)
		return nil
	}
	_, sure, err := s.sendWake(ctx, plan)
	if err != nil {
		s.dependencies.Logger.Debug("a wake could not be repeated", "device", attempt.DeviceID, "reason", err)
		return nil
	}
	if !sure || attempt.Sure {
		return nil
	}
	if err := s.queries.MarkWakeSure(ctx, store.MarkWakeSureParams{DeviceID: attempt.DeviceID, AttemptedAt: attempt.AttemptedAt}); err != nil {
		return fmt.Errorf("remember how a wake was sent: %w", err)
	}
	return nil
}

func toWake(row store.GetDeviceRow, now time.Time) *Wake {
	if row.WakeStartedAt == nil || now.Sub(*row.WakeStartedAt) >= wakeShown {
		return nil
	}
	return &Wake{
		StartedAt:  *row.WakeStartedAt,
		FinishedAt: row.WakeFinishedAt,
		CameOnline: row.WakeCameOnline,
		Sure:       row.WakeSure,
	}
}
