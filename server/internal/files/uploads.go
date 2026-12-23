package files

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/files/store"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const pushCategory = "files"

type description struct {
	name           string
	mediaType      string
	size           int64
	sha256         []byte
	expiresAt      *time.Time
	keepSeconds    *int64
	idempotencyKey *string
	recipientID    *string
}

func (s *Service) begin(ctx context.Context, caller identity.Caller, described description) (store.File, error) {
	now := s.dependencies.Now()
	id, err := uuid.NewV7()
	if err != nil {
		return store.File{}, fmt.Errorf("name the upload: %w", err)
	}
	parameters := store.CreateUploadParams{
		ID:             id,
		DeviceID:       caller.DeviceID,
		RecipientID:    described.recipientID,
		Name:           described.name,
		MediaType:      described.mediaType,
		SizeBytes:      described.size,
		Sha256:         described.sha256,
		ExpiresAt:      described.expiresAt,
		KeepSeconds:    described.keepSeconds,
		IdempotencyKey: described.idempotencyKey,
		Now:            now,
	}
	if described.size == 0 {
		sum := sha256.Sum256(nil)
		if described.sha256 != nil && !bytes.Equal(described.sha256, sum[:]) {
			return store.File{}, errMismatch
		}
		parameters.Sha256 = sum[:]
		parameters.CompletedAt = &now
		if described.keepSeconds != nil {
			expiresAt := now.Add(time.Duration(*described.keepSeconds) * time.Second)
			parameters.ExpiresAt = &expiresAt
		}
	}
	upload, err := s.admitOnce(ctx, parameters)
	if err != nil {
		return store.File{}, err
	}
	if upload.CompletedAt != nil && upload.ID == id {
		s.announce(ctx, caller, upload)
	}
	return upload, nil
}

func (s *Service) admitOnce(ctx context.Context, parameters store.CreateUploadParams) (store.File, error) {
	s.admission.Lock()
	defer s.admission.Unlock()
	if parameters.IdempotencyKey == nil {
		return s.admit(ctx, parameters)
	}
	upload, err := s.queries.GetRepeatedUpload(ctx, store.GetRepeatedUploadParams{
		DeviceID:       parameters.DeviceID,
		IdempotencyKey: *parameters.IdempotencyKey,
		CreatedAfter:   parameters.Now.Add(-uploadLifetime),
		Now:            parameters.Now,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return s.admit(ctx, parameters)
	}
	if err != nil {
		return store.File{}, fmt.Errorf("look for an upload with the same idempotency key: %w", err)
	}
	sameHash := parameters.Sha256 == nil || bytes.Equal(upload.Sha256, parameters.Sha256)
	if upload.SizeBytes != parameters.SizeBytes || !sameHash || !sameText(upload.RecipientID, parameters.RecipientID) {
		return store.File{}, errReused
	}
	return upload, nil
}

func (s *Service) admit(ctx context.Context, parameters store.CreateUploadParams) (store.File, error) {
	promised, err := s.promised(ctx)
	if err != nil {
		return store.File{}, err
	}
	root, err := s.disk.open()
	if err != nil {
		return store.File{}, err
	}
	defer root.Close()
	claimed, err := s.claim(ctx, root)
	if err != nil {
		return store.File{}, err
	}
	if !claimed {
		return store.File{}, errAway
	}
	measured, err := s.measure(s.disk.directory)
	if err != nil {
		return store.File{}, err
	}
	if parameters.SizeBytes > spare(measured, promised) {
		return store.File{}, errNoRoom
	}
	if err := createContent(root, parameters.ID); err != nil {
		return store.File{}, err
	}
	upload, err := s.queries.CreateUpload(ctx, parameters)
	if err != nil {
		return store.File{}, errors.Join(fmt.Errorf("store the upload: %w", err), removeContent(root, parameters.ID))
	}
	return upload, nil
}

func (s *Service) findUpload(ctx context.Context, id uuid.UUID) (store.File, error) {
	now := s.dependencies.Now()
	upload, err := s.queries.GetUpload(ctx, store.GetUploadParams{ID: id, Now: now, CreatedAfter: now.Add(-uploadLifetime)})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.File{}, errNoUpload
	}
	if err != nil {
		return store.File{}, fmt.Errorf("read the upload: %w", err)
	}
	return upload, nil
}

func (s *Service) cancel(ctx context.Context, id uuid.UUID) error {
	discarded, err := s.discard(ctx, id)
	if err != nil || discarded {
		return err
	}
	if _, err := s.findUpload(ctx, id); err != nil {
		return err
	}
	return errComplete
}

func (s *Service) discard(ctx context.Context, id uuid.UUID) (bool, error) {
	deleted, err := s.queries.DiscardUpload(ctx, id)
	if err != nil {
		return false, fmt.Errorf("discard the upload: %w", err)
	}
	if deleted == 0 {
		return false, nil
	}
	s.leases.interrupt(id, errNoUpload)
	s.removeContent(id)
	return true, nil
}

func (s *Service) announce(ctx context.Context, sender identity.Caller, file store.File) {
	s.dependencies.Events.Publish(events.FileCreated, events.FileData{FileID: file.ID.String()})
	if file.RecipientID != nil {
		s.nudge(ctx, *file.RecipientID)
		return
	}
	err := s.dependencies.Push.Send(ctx, core.Message{
		Title:           "New file from " + core.ShortName(sender.DeviceName),
		Body:            file.Name,
		Category:        pushCategory,
		Data:            map[string]string{"fileId": file.ID.String()},
		ExcludeDeviceID: file.DeviceID,
	})
	if err != nil {
		s.dependencies.Logger.Error("announce a file", "file", file.ID, "error", err)
	}
}

func uploadExpiry(upload store.File) time.Time {
	expiry := upload.CreatedAt.Add(uploadLifetime)
	if upload.ExpiresAt != nil && upload.ExpiresAt.Before(expiry) {
		return *upload.ExpiresAt
	}
	return expiry
}

func sameText(one, other *string) bool {
	if one == nil || other == nil {
		return one == other
	}
	return *one == *other
}
