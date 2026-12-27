package files

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/files/store"
)

const (
	markerName = ".tsynapse"
	sweepBatch = 500
)

var errForeignDirectory = errors.New("TSYN_FILES_DIR does not belong to this database, so nothing was cleaned up")

func (s *Service) expire(ctx context.Context) error {
	now := s.dependencies.Now()
	if err := s.warnUndelivered(ctx, now); err != nil {
		return err
	}
	expired, err := s.queries.DeleteExpired(ctx, store.DeleteExpiredParams{
		Now:           now,
		StoppedBefore: now.Add(-uploadLifetime),
		Arriving:      s.leases.taken(),
	})
	if err != nil {
		return fmt.Errorf("delete expired rows: %w", err)
	}
	for _, file := range expired {
		s.leases.interrupt(file.ID, errNoUpload)
		s.removeStored(file)
		if file.CompletedAt != nil {
			s.publishDeleted(file.ID)
		}
	}
	s.takeMessagesBack(ctx, expired)
	s.tellUndelivered(ctx, s.expired, expired)
	if err := s.tellSettled(ctx, now); err != nil {
		return err
	}
	if err := s.forgetGroups(ctx, now); err != nil {
		return err
	}
	if err := s.forgetOffers(ctx, now); err != nil {
		return err
	}
	return s.forgetArrivals(ctx, now)
}

func (s *Service) reconcile(ctx context.Context) error {
	root, err := s.disk.open()
	if err != nil {
		return err
	}
	defer root.Close()
	s.admission.Lock()
	claimed, err := s.claim(ctx, root)
	s.admission.Unlock()
	if err != nil {
		return err
	}
	if !claimed {
		return errForeignDirectory
	}
	if err := s.removeOrphans(ctx, root); err != nil {
		return err
	}
	if err := s.forgetLostFiles(ctx, root); err != nil {
		return err
	}
	if err := s.forgetLostContents(ctx, root); err != nil {
		return err
	}
	return s.findViewTypes(ctx, root)
}

func (s *Service) recognizes(ctx context.Context, root *os.Root) (bool, error) {
	id, err := s.queries.GetFileStoreID(ctx)
	if err != nil {
		return false, fmt.Errorf("read the file store id: %w", err)
	}
	marker, err := root.ReadFile(markerName)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, fmt.Errorf("read the files directory marker: %w", err)
	}
	return strings.TrimSpace(string(marker)) == id.String(), nil
}

func (s *Service) claim(ctx context.Context, root *os.Root) (bool, error) {
	recognized, err := s.recognizes(ctx, root)
	if err != nil || recognized {
		return recognized, err
	}
	contents, previews, err := storedIDs(root)
	if err != nil {
		return false, err
	}
	known, err := s.hasContents(ctx)
	if err != nil {
		return false, err
	}
	if known || len(contents)+len(previews) > 0 {
		return false, nil
	}
	id := uuid.New()
	if err := root.WriteFile(markerName, []byte(id.String()), contentMode); err != nil {
		return false, fmt.Errorf("mark the files directory: %w", err)
	}
	if err := s.queries.SetFileStoreID(ctx, id); err != nil {
		return false, fmt.Errorf("save the file store id: %w", err)
	}
	return true, nil
}

func (s *Service) removeOrphans(ctx context.Context, root *os.Root) error {
	contents, previews, err := storedIDs(root)
	if err != nil {
		return err
	}
	for batch := range slices.Chunk(contents, sweepBatch) {
		if err := s.removeOrphansIn(ctx, root, batch, s.knownContents, uuid.UUID.String); err != nil {
			return err
		}
	}
	for batch := range slices.Chunk(previews, sweepBatch) {
		if err := s.removeOrphansIn(ctx, root, batch, s.queries.FindPreviewIDs, previewName); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) removeOrphansIn(ctx context.Context, root *os.Root, batch []uuid.UUID, find func(context.Context, []uuid.UUID) ([]uuid.UUID, error), nameOf func(uuid.UUID) string) error {
	s.admission.Lock()
	defer s.admission.Unlock()
	known, err := find(ctx, batch)
	if err != nil {
		return err
	}
	for _, id := range batch {
		if slices.Contains(known, id) || s.receiving[id] {
			continue
		}
		if err := removeStored(root, nameOf(id)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) forgetLostFiles(ctx context.Context, root *os.Root) error {
	after := uuid.Nil
	for {
		ids, err := s.queries.ListFileIDs(ctx, store.ListFileIDsParams{After: after, RowLimit: sweepBatch})
		if err != nil {
			return fmt.Errorf("list the file rows: %w", err)
		}
		if len(ids) == 0 {
			return nil
		}
		for _, id := range ids {
			if err := s.forgetIfLost(ctx, root, id); err != nil {
				return err
			}
		}
		after = ids[len(ids)-1]
	}
}

func (s *Service) forgetIfLost(ctx context.Context, root *os.Root, id uuid.UUID) error {
	_, err := root.Stat(id.String())
	if err == nil {
		return nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("look for the content: %w", err)
	}
	deleted, err := s.queries.DeleteLostFile(ctx, id)
	if err != nil {
		return fmt.Errorf("delete the row of a lost file: %w", err)
	}
	for _, file := range deleted {
		s.dependencies.Logger.Warn("forgot a file whose content is gone", "file", id)
		s.removePreview(file.PreviewID)
		if file.CompletedAt != nil {
			s.publishDeleted(id)
		}
	}
	return nil
}
