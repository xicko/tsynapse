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

	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/files/store"
	"github.com/xicko/tsynapse/server/internal/identity"
)

type description struct {
	name           string
	mediaType      string
	size           int64
	sha256         []byte
	expiresAt      *time.Time
	keepSeconds    *int64
	idempotencyKey *string
	recipientID    *string
	group          *GroupMembership
}

type sending struct {
	recipientID *string
	size        int64
	sha256      []byte
}

func uploadedAs(upload store.File) sending {
	return sending{recipientID: upload.RecipientID, size: upload.SizeBytes, sha256: upload.Sha256}
}

func (s sending) isRepeatedBy(wanted sending) bool {
	sameHash := wanted.sha256 == nil || bytes.Equal(s.sha256, wanted.sha256)
	return s.size == wanted.size && sameHash && sameText(s.recipientID, wanted.recipientID)
}

func (s *Service) begin(ctx context.Context, caller identity.Caller, described description) (store.File, error) {
	now := s.dependencies.Now()
	id, err := s.uploadID(ctx, caller.DeviceID, described)
	if err != nil {
		return store.File{}, err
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
		parameters.ExpiresAt = keptUntil(now, described.keepSeconds, described.recipientID, described.expiresAt)
	}
	upload, err := s.admitOnce(ctx, parameters, described.group)
	if err != nil {
		return store.File{}, err
	}
	if upload.CompletedAt != nil && upload.ID == id {
		s.announce(ctx, caller, upload)
	}
	return upload, nil
}

func (s *Service) admitOnce(ctx context.Context, parameters store.CreateUploadParams, group *GroupMembership) (store.File, error) {
	s.admission.Lock()
	defer s.admission.Unlock()
	if parameters.IdempotencyKey == nil {
		return s.admit(ctx, parameters, group)
	}
	upload, err := s.queries.GetRepeatedUpload(ctx, store.GetRepeatedUploadParams{
		DeviceID:       parameters.DeviceID,
		IdempotencyKey: *parameters.IdempotencyKey,
		MovedAfter:     parameters.Now.Add(-uploadLifetime),
		Now:            parameters.Now,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return s.admit(ctx, parameters, group)
	}
	if err != nil {
		return store.File{}, fmt.Errorf("look for an upload with the same idempotency key: %w", err)
	}
	if !uploadedAs(upload).isRepeatedBy(sending{recipientID: parameters.RecipientID, size: parameters.SizeBytes, sha256: parameters.Sha256}) {
		return store.File{}, errReused
	}
	return upload, nil
}

func (s *Service) admit(ctx context.Context, parameters store.CreateUploadParams, group *GroupMembership) (store.File, error) {
	unfinished, err := s.unfinished(ctx)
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
	if err := s.makeRoom(ctx, root, parameters.SizeBytes, unfinished.Promised); err != nil {
		return store.File{}, err
	}
	if err := createContent(root, parameters.ID); err != nil {
		return store.File{}, err
	}
	upload, err := s.createInGroup(ctx, parameters, group)
	if err != nil {
		if problem := removeContent(root, parameters.ID); problem != nil {
			s.dependencies.Logger.Error("leave content for the next cleanup", "file", parameters.ID, "error", problem)
		}
		return store.File{}, err
	}
	return upload, nil
}

func (s *Service) findUpload(ctx context.Context, id uuid.UUID) (store.File, error) {
	now := s.dependencies.Now()
	upload, err := s.queries.GetUpload(ctx, store.GetUploadParams{ID: id, Now: now, MovedAfter: now.Add(-uploadLifetime)})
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
	for _, upload := range deleted {
		s.leases.interrupt(id, errNoUpload)
		s.removeStored(upload)
	}
	return len(deleted) > 0, nil
}

func (s *Service) announce(ctx context.Context, sender identity.Caller, file store.File) {
	s.dependencies.Events.Publish(events.FileCreated, events.FileData{FileID: file.ID.String()})
	if file.RecipientID != nil {
		s.nudge(ctx, *file.RecipientID)
		return
	}
	if file.GroupID != nil {
		s.tellIfComplete(ctx, *file.GroupID)
		return
	}
	s.tellAbout(ctx, sender, file)
}

func uploadExpiry(upload store.File) time.Time {
	expiry := upload.UpdatedAt.Add(uploadLifetime)
	if upload.ExpiresAt != nil && upload.ExpiresAt.Before(expiry) {
		return *upload.ExpiresAt
	}
	return expiry
}

func keptUntil(completedAt time.Time, keepSeconds *int64, recipientID *string, fixed *time.Time) *time.Time {
	if keepSeconds == nil {
		return fixed
	}
	kept := time.Duration(*keepSeconds) * time.Second
	if recipientID != nil {
		kept = max(kept, undeliveredLifetime)
	}
	end := completedAt.Add(kept)
	return &end
}

func sameText(one, other *string) bool {
	if one == nil || other == nil {
		return one == other
	}
	return *one == *other
}
