package backups

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/backup"
	"github.com/xicko/tsynapse/server/internal/backups/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	changeAction   = "backups.change"
	damageMemory   = 8 * 24 * time.Hour
	runMemory      = 365 * 24 * time.Hour
	releaseTimeout = 10 * time.Second
)

var errNoFolder = errors.New("the hub has no folder for its files")

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	place        backup.Place
	news         chan struct{}

	trust      core.Trust
	allowances []core.Allowances
	stopping   context.Context
	stop       context.CancelFunc

	mutex    sync.Mutex
	running  bool
	isAsked  bool
	suspects []string
	beginsAt time.Time
	retryAt  time.Time
	retry    time.Duration
}

func New(dependencies core.Dependencies) *Service {
	stopping, stop := context.WithCancel(context.Background())
	return &Service{
		stopping:     stopping,
		stop:         stop,
		dependencies: dependencies,
		queries:      store.New(dependencies.Database),
		place: backup.Place{
			DatabaseURL: dependencies.Config.DatabaseURL,
			FilesDir:    dependencies.Config.FilesDir,
			Unsaved:     dependencies.Config.Unsaved(),
		},
		news: make(chan struct{}, 1),
	}
}

func (s *Service) UseTrust(trust core.Trust) {
	s.trust = trust
}

func (s *Service) Run(ctx context.Context) error {
	defer s.stop()
	s.beginAt(s.dependencies.Now().Add(firstDelay))
	s.attempt(ctx, "remove what an interrupted trial left", func(ctx context.Context) error { return backup.ForgetTrial(ctx, s.place) })
	s.attempt(ctx, "remove what an interrupted restore left", func(ctx context.Context) error { return backup.ForgetInterrupted(ctx, s.place) })
	s.pause(ctx, firstDelay)
	for ctx.Err() == nil {
		s.attempt(ctx, "look after the backups", s.look)
		s.attempt(ctx, "look after the copies of backups", s.watchCopies)
		s.pause(ctx, lookEvery)
	}
	return nil
}

func (s *Service) beginAt(first time.Time) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.beginsAt = first
}

func (s *Service) attempt(ctx context.Context, name string, task func(context.Context) error) {
	if err := task(ctx); err != nil && ctx.Err() == nil {
		s.dependencies.Logger.Error(name, "error", err)
	}
}

func (s *Service) pause(ctx context.Context, delay time.Duration) {
	select {
	case <-ctx.Done():
	case <-s.news:
	case <-time.After(delay):
	}
}

func (s *Service) wake() {
	poke.Send(s.news)
}

func (s *Service) ask() {
	s.mutex.Lock()
	s.isAsked = true
	s.mutex.Unlock()
	s.wake()
}

func (s *Service) takeAsked() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	isAsked := s.isAsked
	s.isAsked = false
	return isAsked
}

func (s *Service) withVault(use func(vault *backup.Vault) error) (err error) {
	if s.place.FilesDir == "" {
		return errNoFolder
	}
	vault, err := backup.OpenVault(backup.HubVault(s.place.FilesDir))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, vault.Close()) }()
	return use(vault)
}

func (s *Service) list() (kept []backup.Kept, err error) {
	err = s.withVault(func(vault *backup.Vault) error {
		kept, err = vault.List(s.dependencies.Now())
		return err
	})
	return kept, err
}

func (s *Service) state(ctx context.Context) (BackupState, error) {
	settings, err := s.queries.GetSettings(ctx)
	if err != nil {
		return BackupState{}, fmt.Errorf("read the settings of the backups: %w", err)
	}
	now := s.dependencies.Now()
	state := BackupState{
		Enabled:  settings.Enabled,
		Hour:     int(settings.Hour),
		TimeZone: settings.TimeZone,
		Kept:     int(settings.Kept),
	}
	if state.Copies, err = s.copies(ctx, settings); err != nil {
		return BackupState{}, err
	}
	s.mutex.Lock()
	state.Running = s.running
	s.mutex.Unlock()
	if state.DamagedFiles, err = s.queries.GetMostDamaged(ctx, now.Add(-damageMemory)); err != nil {
		return BackupState{}, fmt.Errorf("read what was damaged: %w", err)
	}
	kept, unreadable := s.list()
	state.Stored = len(kept)
	if len(kept) > 0 {
		state.Last = &LastBackup{Name: kept[0].Name, CreatedAt: kept[0].CreatedAt, SizeBytes: kept[0].Size}
	}
	runs, err := s.queries.GetLastRun(ctx)
	if err != nil {
		return BackupState{}, fmt.Errorf("read the last backup: %w", err)
	}
	for _, run := range runs {
		if run.Problem != nil && (state.Last == nil || !run.StartedAt.Before(state.Last.CreatedAt)) {
			state.Problem = &BackupProblem{At: run.FinishedAt, Reason: *run.Problem}
		}
		if run.Name != nil && state.Last != nil && *run.Name == state.Last.Name {
			state.LostFiles = run.LostFiles
		}
	}
	if unreadable != nil {
		state.Problem = &BackupProblem{At: now, Reason: unreadable.Error()}
	}
	state.NextAt, err = s.nextAt(settings, kept, now)
	return state, err
}

func (s *Service) nextAt(settings store.GetSettingsRow, kept []backup.Kept, now time.Time) (*time.Time, error) {
	if !settings.Enabled {
		return nil, nil
	}
	previous, next, err := scheduled(settings, now)
	if err != nil {
		return nil, err
	}
	if len(kept) > 0 && !kept[0].CreatedAt.Before(previous) {
		return &next, nil
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	due := slices.MaxFunc([]time.Time{now, s.beginsAt, s.retryAt}, time.Time.Compare)
	return &due, nil
}

func scheduled(settings store.GetSettingsRow, now time.Time) (previous, next time.Time, err error) {
	zone, err := loadZone(settings.TimeZone)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	previous, next = around(now, int(settings.Hour), zone)
	return previous, next, nil
}

func (s *Service) change(ctx context.Context, input *UpdateBackupSettingsInput) error {
	if zone := input.Body.TimeZone; zone != nil {
		if _, err := loadZone(*zone); err != nil {
			return huma.Error422UnprocessableEntity(err.Error(), &huma.ErrorDetail{Location: "body.timeZone", Message: err.Error()})
		}
	}
	changed, err := s.queries.UpdateSettings(ctx, store.UpdateSettingsParams{
		Enabled:  input.Body.Enabled,
		Hour:     input.Body.Hour,
		TimeZone: input.Body.TimeZone,
		Kept:     input.Body.Kept,
		Now:      s.dependencies.Now(),

		CopiesAsked: input.Body.CopiesAsked,
	})
	if err != nil {
		return fmt.Errorf("change the settings of the backups: %w", err)
	}
	target := fmt.Sprintf("enabled=%t hour=%d zone=%s kept=%d", changed.Enabled, changed.Hour, changed.TimeZone, changed.Kept)
	if err := s.dependencies.Audit.Record(ctx, changeAction, target, core.Succeeded); err != nil {
		s.dependencies.Logger.Error("record a change of the backups", "error", err)
	}
	s.publish()
	return nil
}

func (s *Service) publish() {
	s.dependencies.Events.Publish(events.BackupsUpdated, nil)
}

func (s *Service) setRunning(running bool) {
	s.mutex.Lock()
	s.running = running
	s.mutex.Unlock()
	s.publish()
}

func (s *Service) StoredBytes(context.Context) (size int64, err error) {
	err = s.withVault(func(vault *backup.Vault) error {
		size, err = vault.Size(s.dependencies.Now())
		return err
	})
	if errors.Is(err, errNoFolder) {
		return 0, nil
	}
	return size, err
}

func (s *Service) Releasable(ctx context.Context) int64 {
	var size int64
	err := s.withVault(func(vault *backup.Vault) (err error) {
		size, err = vault.Releasable(s.dependencies.Now())
		return err
	})
	if err != nil && ctx.Err() == nil {
		s.dependencies.Logger.Warn("measure what old backups hold", "error", err)
	}
	return size
}

func (s *Service) Release(ctx context.Context, free int64) {
	limited, cancel := context.WithTimeout(ctx, releaseTimeout)
	defer cancel()
	err := s.withVault(func(vault *backup.Vault) error { return vault.Release(limited, free, s.dependencies.Now()) })
	if err != nil && ctx.Err() == nil {
		s.dependencies.Logger.Warn("give the room of old backups to an upload", "error", err)
	}
}

func newRunID() uuid.UUID {
	return uuid.Must(uuid.NewV7())
}
