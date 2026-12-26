package files

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"runtime"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/files/store"
)

const (
	previewSuffix = ".preview"
	moveBatch     = 20
	movePace      = 5 * time.Second
)

var errOutdated = errors.New("the preview was replaced in the meantime")

func previewName(id uuid.UUID) string {
	return id.String() + previewSuffix
}

func (s *Service) findPreview(ctx context.Context, fileID uuid.UUID) ([]byte, error) {
	for {
		kept, err := s.queries.GetPreview(ctx, fileID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNoFile
		}
		if err != nil {
			return nil, fmt.Errorf("look up the preview: %w", err)
		}
		if kept.Thumbnail != nil || kept.PreviewID == nil {
			return kept.Thumbnail, nil
		}
		content, err := s.readPreview(ctx, *kept.PreviewID, kept.PreviewSha256)
		if !errors.Is(err, errContentLost) {
			return content, err
		}
		forgotten, err := s.queries.ForgetPreview(ctx, store.ForgetPreviewParams{ID: fileID, PreviewID: *kept.PreviewID})
		if err != nil {
			return nil, fmt.Errorf("forget a lost preview: %w", err)
		}
		if forgotten > 0 {
			s.dependencies.Logger.Warn("forgot a preview that is gone or damaged", "file", fileID)
		}
	}
}

func (s *Service) readPreview(ctx context.Context, id uuid.UUID, digest []byte) ([]byte, error) {
	root, err := s.disk.open()
	if err != nil {
		return nil, err
	}
	defer root.Close()
	content, err := root.ReadFile(previewName(id))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("read the preview: %w", err)
	}
	if found := sha256.Sum256(content); err == nil && string(found[:]) == string(digest) {
		return content, nil
	}
	ours, err := s.recognizes(ctx, root)
	switch {
	case err != nil:
		return nil, err
	case !ours:
		return nil, errAway
	default:
		return nil, errContentLost
	}
}

func (s *Service) savePreview(ctx context.Context, fileID uuid.UUID, content []byte, movedFrom *time.Time) error {
	digest := sha256.Sum256(content)
	made := store.SetPreviewParams{FileID: fileID, PreviewID: uuid.New(), PreviewBytes: int64(len(content)), PreviewSha256: digest[:]}
	root, err := s.openStore(ctx)
	if err != nil {
		return err
	}
	defer root.Close()
	s.expect(made.PreviewID)
	defer s.settleContent(made.PreviewID)
	name := previewName(made.PreviewID)
	if err := writePreview(root, name, content); err != nil {
		return errors.Join(err, removeStored(root, name))
	}
	replaced, err := s.usePreview(ctx, made, movedFrom)
	if errors.Is(err, errNoFile) || errors.Is(err, errOutdated) {
		return errors.Join(err, removeStored(root, name))
	}
	if err != nil {
		return fmt.Errorf("save the preview: %w", err)
	}
	s.removePreview(replaced)
	return nil
}

func (s *Service) usePreview(ctx context.Context, made store.SetPreviewParams, movedFrom *time.Time) (replaced *uuid.UUID, err error) {
	err = pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := store.New(transaction)
		var err error
		if replaced, err = queries.LockPreview(ctx, made.FileID); errors.Is(err, pgx.ErrNoRows) {
			return errNoFile
		} else if err != nil {
			return err
		}
		dropped, err := queries.DropThumbnail(ctx, store.DropThumbnailParams{FileID: made.FileID, CreatedAt: movedFrom})
		if err != nil {
			return err
		}
		if movedFrom != nil && dropped == 0 {
			return errOutdated
		}
		return queries.SetPreview(ctx, made)
	})
	return replaced, err
}

func (s *Service) movePreviews(ctx context.Context) (areLeft bool, err error) {
	thumbnails, err := s.queries.ListThumbnails(ctx, moveBatch)
	if err != nil {
		return true, fmt.Errorf("list the previews in the database: %w", err)
	}
	for _, thumbnail := range thumbnails {
		err := s.savePreview(ctx, thumbnail.FileID, thumbnail.Content, &thumbnail.CreatedAt)
		if err != nil && !errors.Is(err, errNoFile) && !errors.Is(err, errOutdated) {
			return true, err
		}
	}
	return len(thumbnails) == moveBatch, nil
}

func (s *Service) removePreview(id *uuid.UUID) {
	if id == nil {
		return
	}
	if err := s.disk.remove(previewName(*id)); err != nil {
		s.dependencies.Logger.Error("leave a preview for the next cleanup", "preview", *id, "error", err)
	}
}

func writePreview(root *os.Root, name string, content []byte) error {
	file, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, contentMode)
	if err != nil {
		return fmt.Errorf("create the preview: %w", err)
	}
	_, err = file.Write(content)
	if err := errors.Join(err, file.Sync(), file.Close()); err != nil {
		return fmt.Errorf("write the preview: %w", err)
	}
	return syncDirectory(root)
}

func syncDirectory(root *os.Root) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	directory, err := root.Open(".")
	if err != nil {
		return fmt.Errorf("open the files directory: %w", err)
	}
	if err := errors.Join(directory.Sync(), directory.Close()); err != nil {
		return fmt.Errorf("write the files directory to disk: %w", err)
	}
	return nil
}
