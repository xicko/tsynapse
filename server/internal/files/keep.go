package files

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/filename"
	"github.com/xicko/tsynapse/server/internal/files/store"
)

func (s *Service) Keep(ctx context.Context, wanted core.Copy) (core.StoredFile, error) {
	if wanted.Written != nil {
		digest := sha256.Sum256(wanted.Written)
		wanted.SizeBytes, wanted.SHA256 = int64(len(wanted.Written)), digest[:]
	}
	s.keeping.Lock()
	defer s.keeping.Unlock()
	known, err := s.queries.FindKeptContent(ctx, store.FindKeptContentParams{Sha256: wanted.SHA256, SizeBytes: wanted.SizeBytes})
	if err == nil {
		return core.StoredFile{ID: known.ID, Name: known.Name, WasThere: true}, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return core.StoredFile{}, fmt.Errorf("look for the same content: %w", err)
	}
	id, err := uuid.NewV7()
	if err != nil {
		return core.StoredFile{}, fmt.Errorf("name the copy: %w", err)
	}
	root, err := s.admitContent(ctx, id, wanted.SizeBytes)
	if err != nil {
		return core.StoredFile{}, err
	}
	defer root.Close()
	defer s.settleContent(id)
	kept, err := s.keepCopy(ctx, root, id, wanted)
	if err != nil {
		return core.StoredFile{}, errors.Join(err, removeContent(root, id))
	}
	s.dependencies.Events.Publish(events.FileCreated, events.FileData{FileID: id.String()})
	return core.StoredFile{ID: id, Name: kept.Name}, nil
}

func (s *Service) keepCopy(ctx context.Context, root *os.Root, id uuid.UUID, wanted core.Copy) (store.File, error) {
	if err := copyContent(root, id, wanted); err != nil {
		return store.File{}, err
	}
	name, err := s.freeName(ctx, filename.Safe(wanted.Name))
	if err != nil {
		return store.File{}, err
	}
	viewType, err := s.viewTypeOfStored(root, id, name)
	if err != nil {
		return store.File{}, err
	}
	kept, err := s.queries.KeepFile(ctx, store.KeepFileParams{
		ID: id, DeviceID: wanted.DeviceID, Name: name, MediaType: wanted.MediaType, SizeBytes: wanted.SizeBytes,
		Sha256: wanted.SHA256, ViewType: viewType, ProjectName: wanted.ProjectName, Now: s.dependencies.Now(),
	})
	if err != nil {
		return store.File{}, fmt.Errorf("store the copy: %w", err)
	}
	return kept, nil
}

func copyContent(root *os.Root, id uuid.UUID, wanted core.Copy) (err error) {
	source, err := sourceOf(root, wanted)
	if err != nil {
		return err
	}
	defer source.Close()
	target, err := root.OpenFile(id.String(), os.O_WRONLY, contentMode)
	if err != nil {
		return fmt.Errorf("open the copy: %w", err)
	}
	defer func() { err = errors.Join(err, target.Close()) }()
	digest := sha256.New()
	written, err := io.Copy(io.MultiWriter(target, digest), source)
	switch {
	case errors.Is(err, syscall.ENOSPC):
		return errNoRoom
	case err != nil:
		return fmt.Errorf("copy the content: %w", err)
	case written != wanted.SizeBytes || string(digest.Sum(nil)) != string(wanted.SHA256):
		return errNoCopy
	}
	if err := target.Sync(); err != nil {
		return fmt.Errorf("flush the copy: %w", err)
	}
	return nil
}

func sourceOf(root *os.Root, wanted core.Copy) (io.ReadCloser, error) {
	if wanted.Written != nil {
		return io.NopCloser(bytes.NewReader(wanted.Written)), nil
	}
	source, err := openContent(root, wanted.ContentID)
	if errors.Is(err, errContentLost) {
		return nil, errNoCopy
	}
	return source, err
}

func (s *Service) freeName(ctx context.Context, name string) (string, error) {
	names, err := s.queries.ListNamesLike(ctx, strings.TrimSuffix(name, filepath.Ext(name)))
	if err != nil {
		return "", fmt.Errorf("look for files with the same name: %w", err)
	}
	taken := make(map[string]bool, len(names))
	for _, known := range names {
		taken[strings.ToLower(known)] = true
	}
	for number := 1; ; number++ {
		if free := filename.Numbered(name, number); !taken[strings.ToLower(free)] {
			return free, nil
		}
	}
}

func (s *Service) FindSent(ctx context.Context, sent core.SentFile) ([]core.StoredFile, error) {
	known, err := s.queries.FindSent(ctx, store.FindSentParams{DeviceID: sent.DeviceID, Name: sent.Name, SizeBytes: sent.SizeBytes})
	if err != nil {
		return nil, fmt.Errorf("look for a file that was sent: %w", err)
	}
	found := make([]core.StoredFile, 0, len(known))
	for _, one := range known {
		found = append(found, core.StoredFile{ID: one.ID, Name: sent.Name, SHA256: hex.EncodeToString(one.Sha256), IsGroup: one.IsGroup, WasThere: true})
	}
	return found, nil
}
