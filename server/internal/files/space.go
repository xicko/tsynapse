package files

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/files/store"
)

const (
	reservationLifetime = time.Hour
	reclaimableAfter    = 24 * time.Hour
	reservedBytes       = 1 << 30
)

func (s *Service) usage(ctx context.Context) (FileSpace, error) {
	stored, err := s.queries.SumStoredBytes(ctx)
	if err != nil {
		return FileSpace{}, fmt.Errorf("add up the stored files: %w", err)
	}
	unfinished, err := s.unfinished(ctx)
	if err != nil {
		return FileSpace{}, err
	}
	measured, err := s.measureStore()
	if err != nil {
		return FileSpace{}, err
	}
	return FileSpace{
		UsedBytes:          stored,
		FreeBytes:          measured.Free,
		AvailableBytes:     max(0, spare(measured, unfinished.Promised)+unfinished.Reclaimable+s.dependencies.Backups.Releasable(ctx)),
		TotalBytes:         measured.Total,
		UnfinishedBytes:    unfinished.Received,
		UndeliveredSeconds: int64(undeliveredLifetime / time.Second),
	}, nil
}

func (s *Service) unfinished(ctx context.Context) (store.SumUnfinishedBytesRow, error) {
	now := s.dependencies.Now()
	sums, err := s.queries.SumUnfinishedBytes(ctx, store.SumUnfinishedBytesParams{
		ActiveAfter:   now.Add(-reservationLifetime),
		StoppedBefore: now.Add(-reclaimableAfter),
		Arriving:      s.leases.taken(),
	})
	if err != nil {
		return store.SumUnfinishedBytesRow{}, fmt.Errorf("add up the unfinished uploads: %w", err)
	}
	return sums, nil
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

func (s *Service) makeRoom(ctx context.Context, root *os.Root, size, promised int64) error {
	measured, err := s.measure(s.disk.directory)
	if err != nil {
		return err
	}
	missing := size - spare(measured, promised)
	if missing <= 0 {
		return nil
	}
	needed := size + promised + reservedBytes
	for _, giveBack := range []func(missing int64) error{
		func(missing int64) error { return s.reclaim(ctx, root, missing) },
		func(int64) error { s.dependencies.Backups.Release(ctx, needed); return nil },
		func(missing int64) error { return s.reclaim(ctx, root, missing) },
	} {
		if err := giveBack(missing); err != nil {
			return err
		}
		if measured, err = s.measure(s.disk.directory); err != nil {
			return err
		}
		if missing = needed - measured.Free; missing <= 0 {
			return nil
		}
	}
	return errNoRoom
}

func (s *Service) reclaim(ctx context.Context, root *os.Root, missing int64) error {
	stoppedBefore := s.dependencies.Now().Add(-reclaimableAfter)
	reclaimed, err := s.queries.ReclaimUploads(ctx, store.ReclaimUploadsParams{
		Missing:       missing,
		StoppedBefore: stoppedBefore,
		Arriving:      s.leases.taken(),
	})
	if err != nil {
		return fmt.Errorf("take back the space of unfinished uploads: %w", err)
	}
	for _, upload := range reclaimed {
		s.discardContent(root, upload.ID)
		s.removePreview(upload.PreviewID)
	}
	return nil
}

func (s *Service) discardContent(root *os.Root, id uuid.UUID) {
	s.leases.interrupt(id, errNoUpload)
	s.dependencies.Logger.Info("took back the space of an unfinished upload", "file", id)
	if err := removeContent(root, id); err != nil {
		s.dependencies.Logger.Error("leave content for the next cleanup", "file", id, "error", err)
	}
}
