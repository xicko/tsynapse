package files

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/files/store"
	"github.com/xicko/tsynapse/server/internal/gathering"
)

const (
	uploadLifetime    = 7 * 24 * time.Hour
	idleTimeout       = 30 * time.Second
	saveTimeout       = 15 * time.Second
	expiryInterval    = time.Minute
	reconcileInterval = time.Hour
)

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	disk         disk
	leases       *leases
	fetches      *fetches
	drawing      chan struct{}
	arrived      *gathering.Gatherer[arrivedFiles]
	expiring     *gathering.Gatherer[undeliveredFiles]
	expired      *gathering.Gatherer[undeliveredFiles]
	admission    sync.Mutex
	keeping      sync.Mutex
	receiving    map[uuid.UUID]bool
	owners       []core.ContentOwner
	measure      func(directory string) (diskspace.Space, error)
	trend        diskspace.Trend
	idle         time.Duration
	patience     time.Duration
	stopping     context.Context
	stop         context.CancelCauseFunc
	framers      []string
}

func New(dependencies core.Dependencies) *Service {
	stopping, stop := context.WithCancelCause(context.Background())
	made := &Service{
		dependencies: dependencies,
		queries:      store.New(dependencies.Database),
		framers:      dependencies.Config.Origins(),
		disk:         disk{directory: dependencies.Config.FilesDir},
		leases:       newLeases(),
		fetches:      newFetches(),
		drawing:      make(chan struct{}, 1),
		receiving:    map[uuid.UUID]bool{},
		measure:      diskspace.Measure,
		idle:         idleTimeout,
		patience:     idleTimeout + saveTimeout,
		stopping:     stopping,
		stop:         stop,
	}
	made.arrived = gathering.New(filesPace, made.sendArrived)
	made.expiring = gathering.New(undeliveredPace, made.sendExpiring)
	made.expired = gathering.New(undeliveredPace, made.sendExpired)
	return made
}

func (s *Service) Run(ctx context.Context) error {
	root, err := s.disk.open()
	if err != nil {
		return fmt.Errorf("TSYN_FILES_DIR: %w", err)
	}
	if err := root.Close(); err != nil {
		return fmt.Errorf("TSYN_FILES_DIR: %w", err)
	}
	defer s.stop(errStopping)
	defer s.endMessages()

	expiry := time.NewTicker(expiryInterval)
	defer expiry.Stop()
	reconciliation := time.NewTicker(reconcileInterval)
	defer reconciliation.Stop()

	s.attempt(ctx, "delete expired files", s.expire)
	s.attempt(ctx, "match files with their rows", s.reconcile)
	moving := time.NewTimer(movePace)
	defer moving.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-expiry.C:
			s.attempt(ctx, "delete expired files", s.expire)
		case <-reconciliation.C:
			s.attempt(ctx, "match files with their rows", s.reconcile)
		case <-moving.C:
			s.attempt(ctx, "move previews out of the database", func(ctx context.Context) error {
				areLeft, err := s.movePreviews(ctx)
				if err != nil {
					moving.Reset(reconcileInterval)
				} else if areLeft {
					moving.Reset(movePace)
				}
				return err
			})
		}
	}
}

func (s *Service) endMessages() {
	s.arrived.End()
	s.expiring.End()
	s.expired.End()
}

func (s *Service) attempt(ctx context.Context, name string, task func(context.Context) error) {
	if err := task(ctx); err != nil && ctx.Err() == nil {
		s.dependencies.Logger.Error(name, "error", err)
	}
}

func (s *Service) find(ctx context.Context, id uuid.UUID) (store.File, error) {
	file, err := s.queries.GetFile(ctx, store.GetFileParams{ID: id, Now: s.dependencies.Now()})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.File{}, errNoFile
	}
	if err != nil {
		return store.File{}, fmt.Errorf("read the file: %w", err)
	}
	return file, nil
}

func (s *Service) findByText(ctx context.Context, text string) (store.File, error) {
	id, err := uuid.Parse(text)
	if err != nil {
		return store.File{}, errNoFile
	}
	return s.find(ctx, id)
}

func (s *Service) remove(ctx context.Context, id uuid.UUID) error {
	removed, err := s.removeTogether(ctx, []uuid.UUID{id}, nil)
	if err == nil && removed == 0 {
		return errNoFile
	}
	return err
}

func (s *Service) removeContent(id uuid.UUID) {
	if err := s.disk.remove(id.String()); err != nil {
		s.dependencies.Logger.Error("leave content for the next cleanup", "file", id, "error", err)
	}
}

func (s *Service) removeStored(file store.File) {
	s.removeContent(file.ID)
	s.removePreview(file.PreviewID)
}

func (s *Service) publishDeleted(id uuid.UUID) {
	s.dependencies.Events.Publish(events.FileDeleted, events.FileData{FileID: id.String()})
}

func (s *Service) openStore(ctx context.Context) (*os.Root, error) {
	root, err := s.disk.open()
	if err != nil {
		return nil, err
	}
	recognized, err := s.recognizes(ctx, root)
	if err == nil && !recognized {
		err = errAway
	}
	if err != nil {
		return nil, errors.Join(err, root.Close())
	}
	return root, nil
}
