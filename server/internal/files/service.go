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
	uploadLifetime      = 24 * time.Hour
	reservationLifetime = time.Hour
	idleTimeout         = 30 * time.Second
	saveTimeout         = 15 * time.Second
	expiryInterval      = time.Minute
	reconcileInterval   = time.Hour
	reservedBytes       = 1 << 30
)

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	disk         disk
	leases       *leases
	arrived      *gathering.Gatherer[arrivedFiles]
	admission    sync.Mutex
	measure      func(directory string) (diskspace.Space, error)
	idle         time.Duration
	patience     time.Duration
	stopping     context.Context
	stop         context.CancelCauseFunc
}

func New(dependencies core.Dependencies) *Service {
	stopping, stop := context.WithCancelCause(context.Background())
	made := &Service{
		dependencies: dependencies,
		queries:      store.New(dependencies.Database),
		disk:         disk{directory: dependencies.Config.FilesDir},
		leases:       newLeases(),
		measure:      diskspace.Measure,
		idle:         idleTimeout,
		patience:     idleTimeout + saveTimeout,
		stopping:     stopping,
		stop:         stop,
	}
	made.arrived = gathering.New(filesPace, made.sendArrived)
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
	defer s.arrived.End()

	expiry := time.NewTicker(expiryInterval)
	defer expiry.Stop()
	reconciliation := time.NewTicker(reconcileInterval)
	defer reconciliation.Stop()

	s.attempt(ctx, "delete expired files", s.expire)
	s.attempt(ctx, "match files with their rows", s.reconcile)
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-expiry.C:
			s.attempt(ctx, "delete expired files", s.expire)
		case <-reconciliation.C:
			s.attempt(ctx, "match files with their rows", s.reconcile)
		}
	}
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

func (s *Service) remove(ctx context.Context, id uuid.UUID) error {
	deleted, err := s.queries.DeleteFile(ctx, id)
	if err != nil {
		return fmt.Errorf("delete the file: %w", err)
	}
	if deleted == 0 {
		return errNoFile
	}
	s.removeContent(id)
	s.publishDeleted(id)
	return nil
}

func (s *Service) removeContent(id uuid.UUID) {
	if err := s.disk.remove(id); err != nil {
		s.dependencies.Logger.Error("leave content for the next cleanup", "file", id, "error", err)
	}
}

func (s *Service) publishDeleted(id uuid.UUID) {
	s.dependencies.Events.Publish(events.FileDeleted, events.FileData{FileID: id.String()})
}

func (s *Service) usage(ctx context.Context) (FileSpace, error) {
	stored, err := s.queries.SumStoredBytes(ctx)
	if err != nil {
		return FileSpace{}, fmt.Errorf("add up the stored files: %w", err)
	}
	promised, err := s.promised(ctx)
	if err != nil {
		return FileSpace{}, err
	}
	measured, err := s.measureStore()
	if err != nil {
		return FileSpace{}, err
	}
	return FileSpace{
		UsedBytes:      stored,
		FreeBytes:      measured.Free,
		AvailableBytes: max(0, spare(measured, promised)),
		TotalBytes:     measured.Total,
	}, nil
}

func (s *Service) promised(ctx context.Context) (int64, error) {
	now := s.dependencies.Now()
	pending, err := s.queries.SumPendingBytes(ctx, store.SumPendingBytesParams{
		CreatedAfter: now.Add(-uploadLifetime),
		ActiveAfter:  now.Add(-reservationLifetime),
	})
	if err != nil {
		return 0, fmt.Errorf("add up the unfinished uploads: %w", err)
	}
	return pending, nil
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

func (s *Service) measureStore() (diskspace.Space, error) {
	root, err := s.disk.open()
	if err != nil {
		return diskspace.Space{}, err
	}
	defer root.Close()
	return s.measure(s.disk.directory)
}

func spare(measured diskspace.Space, promised int64) int64 {
	return measured.Free - promised - reservedBytes
}
