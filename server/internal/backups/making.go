package backups

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/backup"
	"github.com/xicko/tsynapse/server/internal/backups/store"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/version"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	longestRun     = 12 * time.Hour
	longestProblem = 900
	hoursInWords   = 72
)

var errTrial = errors.New("a trial could not restore the backup")

func (s *Service) look(ctx context.Context) error {
	settings, err := s.queries.GetSettings(ctx)
	if err != nil {
		return fmt.Errorf("read the settings of the backups: %w", err)
	}
	foundDamage, err := s.examineSuspects(ctx)
	if err != nil {
		return err
	}
	if isAsked := s.takeAsked(); !foundDamage && (!isAsked || s.hasJustSaved()) {
		isDue, err := s.isDue(settings)
		if err != nil || !isDue {
			return err
		}
	}
	s.setRunning(true)
	defer s.setRunning(false)
	problem := s.make(ctx, settings)
	if ctx.Err() != nil {
		return nil
	}
	if err := s.queries.DeleteOldRuns(ctx, s.dependencies.Now().Add(-runMemory)); err != nil {
		return fmt.Errorf("forget old backups: %w", err)
	}
	s.conclude(problem)
	return nil
}

func (s *Service) hasJustSaved() bool {
	kept, err := s.list()
	return err == nil && len(kept) > 0 && s.dependencies.Now().Sub(kept[0].CreatedAt).Abs() < time.Second
}

func (s *Service) isDue(settings store.GetSettingsRow) (bool, error) {
	now := s.dependencies.Now()
	s.mutex.Lock()
	waits := s.retryAt.After(now)
	s.mutex.Unlock()
	if !settings.Enabled || waits {
		return false, nil
	}
	previous, _, err := scheduled(settings, now)
	if err != nil {
		return false, err
	}
	kept, err := s.list()
	if err != nil {
		s.dependencies.Logger.Warn("list the backups", "error", err)
		return true, nil
	}
	last, isThere := newestOfUse(kept)
	return !isThere || last.CreatedAt.Before(previous), nil
}

func newestOfUse(kept []backup.Kept) (backup.Kept, bool) {
	for _, one := range kept {
		if one.Reason != backup.BeforeRestore {
			return one, true
		}
	}
	return backup.Kept{}, false
}

func (s *Service) make(ctx context.Context, settings store.GetSettingsRow) error {
	run := store.AddRunParams{ID: newRunID(), StartedAt: s.dependencies.Now()}
	limited, cancel := context.WithTimeout(ctx, longestRun)
	defer cancel()
	problem := s.withVault(func(vault *backup.Vault) error { return s.fill(limited, vault, settings, &run) })
	if ctx.Err() != nil {
		return problem
	}
	run.FinishedAt = s.dependencies.Now()
	if problem != nil {
		reason := shorten.To(problem.Error(), longestProblem)
		run.Problem = &reason
		s.dependencies.Logger.Error("save the data of the hub", "error", problem)
	}
	if err := s.queries.AddRun(ctx, run); err != nil {
		s.dependencies.Logger.Error("store the result of a backup", "error", err)
	}
	return problem
}

func (s *Service) fill(ctx context.Context, vault *backup.Vault, settings store.GetSettingsRow, run *store.AddRunParams) error {
	now := run.StartedAt
	saved, err := vault.Save(ctx, s.place, backup.Request{Version: version.Current(), Now: now})
	if err != nil {
		return err
	}
	run.Name, run.SizeBytes = &saved.Name, saved.Size
	run.Files, run.LostFiles = int64(saved.Files), int64(len(saved.Lost))
	s.dependencies.Logger.Info("saved the data of the hub", "name", saved.Name, "bytes", saved.Size, "files", saved.Files, "new", len(saved.Added), "lost", len(saved.Lost))
	s.publish()

	added := make(map[string]struct{}, len(saved.Added))
	for _, checksum := range saved.Added {
		added[checksum] = struct{}{}
	}
	damaged, err := vault.ExamineContents(ctx, func(checksum string) bool {
		_, isNew := added[checksum]
		return isNew || backup.IsDueThisWeek(checksum, now)
	})
	run.DamagedFiles = int64(len(damaged))
	if err != nil {
		s.dependencies.Logger.Error("check the saved files", "error", err)
	}
	broken, err := vault.ExamineBackups(ctx, now, func(name string) bool { return backup.IsDueThisWeek(name, now) })
	if err != nil {
		s.dependencies.Logger.Error("check the older backups", "error", err)
	}
	if len(broken) > 0 {
		s.dependencies.Logger.Error("older backups are damaged and do not count any more", "names", broken)
	}
	if err := vault.Tidy(ctx, int(settings.Kept), saved.Name, now); err != nil {
		s.dependencies.Logger.Error("remove old backups", "error", err)
	}
	s.tellKeepers(ctx)
	return s.try(ctx, vault, settings, saved.Name)
}

func (s *Service) try(ctx context.Context, vault *backup.Vault, settings store.GetSettingsRow, name string) error {
	now := s.dependencies.Now()
	if settings.TriedAt != nil && now.Sub(*settings.TriedAt) < trialEvery {
		return nil
	}
	err := vault.Try(ctx, s.place, name)
	if errors.As(err, new(*backup.NoRoomError)) {
		s.dependencies.Logger.Warn("there is no room to try a backup", "error", err)
		return nil
	}
	if err != nil {
		return fmt.Errorf("%w: %w", errTrial, err)
	}
	if err := s.queries.SetTried(ctx, now); err != nil {
		s.dependencies.Logger.Error("store when a backup was tried", "error", err)
	}
	return nil
}

func (s *Service) conclude(problem error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if problem == nil {
		s.retry, s.retryAt = 0, time.Time{}
	} else {
		s.retry = min(max(s.retry*retryFactor, firstRetry), lastRetry)
		s.retryAt = s.dependencies.Now().Add(s.retry)
	}
}

func inWords(duration time.Duration) wording.Text {
	hours := int(duration.Hours())
	if hours < hoursInWords {
		return wording.Say("%d hours", hours)
	}
	return wording.Say("%d days", hours/24)
}
