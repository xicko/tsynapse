package files

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding"
	"errors"
	"fmt"
	"hash"
	"os"
	"syscall"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/files/store"
	"github.com/xicko/tsynapse/server/internal/identity"
)

type progress struct {
	received int64
	complete bool
}

type resumableHash interface {
	hash.Hash
	encoding.BinaryMarshaler
	encoding.BinaryUnmarshaler
}

func (s *Service) receive(ctx context.Context, sender identity.Caller, id uuid.UUID, offset int64, chunk *incoming) (progress, error) {
	if err := chunk.checkType(); err != nil {
		return progress{}, err
	}
	ctx, done := s.untilStopped(ctx)
	defer done()
	turn, release, err := s.leases.acquire(ctx, id, chunk.ear, s.patience)
	if err != nil {
		return progress{}, s.turnedAway(ctx, id, err)
	}
	defer release()
	reached, err := s.receiveInTurn(turn, sender, id, offset, chunk)
	if err != nil {
		return progress{}, explain(turn, err)
	}
	return reached, nil
}

func (s *Service) dismiss(chunk *incoming) {
	if s.stopping.Err() != nil {
		chunk.dropRest()
		return
	}
	chunk.hurryRest()
}

func (s *Service) turnedAway(ctx context.Context, id uuid.UUID, cause error) error {
	if !errors.Is(cause, errBusy) {
		return fmt.Errorf("wait for the upload: %w", cause)
	}
	upload, err := s.findUpload(ctx, id)
	if err != nil {
		return err
	}
	return atOffset(cause, upload.ReceivedBytes)
}

func (s *Service) receiveInTurn(ctx context.Context, sender identity.Caller, id uuid.UUID, offset int64, chunk *incoming) (progress, error) {
	upload, err := s.findUpload(ctx, id)
	if err != nil {
		return progress{}, err
	}
	if offset != upload.ReceivedBytes {
		return progress{}, atOffset(errWrongOffset, upload.ReceivedBytes)
	}
	allowed := min(upload.SizeBytes-offset, maxChunk)
	if chunk.length > allowed {
		return progress{}, atOffset(errTooLong, offset)
	}
	if upload.CompletedAt != nil {
		return s.receiveNothing(ctx, chunk, offset)
	}
	return s.receiveChunk(ctx, sender, upload, chunk, allowed)
}

func (s *Service) receiveNothing(ctx context.Context, chunk *incoming, offset int64) (progress, error) {
	reader, stop := chunk.guarded(ctx, s.idle)
	defer stop()
	if !atEnd(reader) {
		return progress{}, atOffset(errTooLong, offset)
	}
	return progress{received: offset, complete: true}, nil
}

func (s *Service) receiveChunk(ctx context.Context, sender identity.Caller, upload store.File, chunk *incoming, allowed int64) (progress, error) {
	offset := upload.ReceivedBytes
	root, err := s.openStore(ctx)
	if err != nil {
		return progress{}, err
	}
	defer root.Close()
	if err := s.goOn(ctx, root, upload, chunk.atMost(allowed)); err != nil {
		return progress{}, err
	}
	digest, err := resumeHash(upload.HashState)
	if err != nil {
		return progress{}, err
	}
	copied, err := s.write(ctx, root, upload, chunk, digest, allowed)
	switch {
	case errors.Is(err, errContentLost):
		if _, err := s.discard(ctx, upload.ID); err != nil {
			return progress{}, err
		}
		return progress{}, errNoUpload
	case errors.Is(err, errChunkTooLong):
		return progress{}, atOffset(errTooLong, offset)
	case errors.Is(err, syscall.ENOSPC):
		return progress{}, atOffset(errNoRoom, offset)
	case err != nil:
		return progress{}, err
	}
	saved, err := s.save(ctx, sender, root, upload, offset+copied.written, digest)
	if err != nil {
		return progress{}, err
	}
	if copied.received != nil && !saved.complete {
		return progress{}, atOffset(interruption(ctx, copied.received), saved.received)
	}
	return saved, nil
}

func (s *Service) goOn(ctx context.Context, root *os.Root, upload store.File, size int64) error {
	now := s.dependencies.Now()
	if now.Sub(upload.UpdatedAt) >= reservationLifetime {
		continued, err := s.queries.ContinueUpload(ctx, store.ContinueUploadParams{ID: upload.ID, Now: now})
		if err != nil {
			return fmt.Errorf("continue the upload: %w", err)
		}
		if continued == 0 {
			return errNoUpload
		}
	}
	measured, err := s.measure(s.disk.directory)
	if err != nil || size <= spare(measured, 0) {
		return err
	}
	s.admission.Lock()
	defer s.admission.Unlock()
	if err := s.makeRoom(ctx, root, size, 0); !errors.Is(err, errNoRoom) {
		return err
	}
	return atOffset(errNoRoom, upload.ReceivedBytes)
}

func (s *Service) write(ctx context.Context, root *os.Root, upload store.File, chunk *incoming, digest hash.Hash, allowed int64) (transfer, error) {
	file, err := resumeContent(root, upload.ID, upload.ReceivedBytes)
	if err != nil {
		return transfer{}, err
	}
	copied, err := chunk.copyTo(ctx, file, digest, allowed, s.idle)
	if err != nil {
		return copied, errors.Join(err, file.Close())
	}
	if err := file.Sync(); err != nil {
		return copied, errors.Join(fmt.Errorf("flush the chunk: %w", err), file.Close())
	}
	if err := file.Close(); err != nil {
		return copied, fmt.Errorf("close the content: %w", err)
	}
	return copied, nil
}

func (s *Service) save(ctx context.Context, sender identity.Caller, root *os.Root, upload store.File, received int64, digest resumableHash) (progress, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), saveTimeout)
	defer cancel()
	if received == upload.SizeBytes {
		return s.complete(ctx, sender, root, upload, digest.Sum(nil))
	}
	state, err := digest.MarshalBinary()
	if err != nil {
		return progress{}, fmt.Errorf("save the hash: %w", err)
	}
	saved, err := s.queries.AdvanceUpload(ctx, store.AdvanceUploadParams{
		ID:            upload.ID,
		PreviousBytes: upload.ReceivedBytes,
		ReceivedBytes: received,
		HashState:     state,
		Now:           s.dependencies.Now(),
	})
	if err != nil {
		return progress{}, fmt.Errorf("save the progress: %w", err)
	}
	if saved == 0 {
		return progress{}, errNoUpload
	}
	return progress{received: received}, nil
}

func (s *Service) complete(ctx context.Context, sender identity.Caller, root *os.Root, upload store.File, sum []byte) (progress, error) {
	if upload.Sha256 != nil && !bytes.Equal(upload.Sha256, sum) {
		if _, err := s.discard(ctx, upload.ID); err != nil {
			return progress{}, err
		}
		return progress{}, errMismatch
	}
	now := s.dependencies.Now()
	completed := store.CompleteUploadParams{
		ID:            upload.ID,
		PreviousBytes: upload.ReceivedBytes,
		Sha256:        sum,
		ViewType:      s.viewTypeOfArrived(root, upload),
		ExpiresAt:     keptUntil(now, upload.KeepSeconds, upload.RecipientID, upload.ExpiresAt),
		Now:           now,
	}
	err := s.completeInGroup(ctx, completed, upload)
	if errors.Is(err, errGroupFull) {
		_, problem := s.discard(ctx, upload.ID)
		return progress{}, cmp.Or(problem, err)
	}
	if err != nil {
		return progress{}, err
	}
	s.announce(ctx, sender, upload)
	return progress{received: upload.SizeBytes, complete: true}, nil
}

func resumeHash(state []byte) (resumableHash, error) {
	digest, resumable := sha256.New().(resumableHash)
	if !resumable {
		return nil, errors.New("the hash of the file cannot be continued")
	}
	if len(state) == 0 {
		return digest, nil
	}
	if err := digest.UnmarshalBinary(state); err != nil {
		return nil, fmt.Errorf("resume the hash: %w", err)
	}
	return digest, nil
}
