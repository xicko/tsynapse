package files

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"syscall"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
)

func (s *Service) UseOwner(owner core.ContentOwner) {
	s.owners = append(s.owners, owner)
}

func (s *Service) Receive(ctx context.Context, arriving core.Arriving, keep func(ctx context.Context, content *os.File, received core.Received) error) error {
	body := incomingFrom(arriving.Request)
	ctx, done := s.untilStopped(ctx)
	defer done()
	err := s.receiveContent(ctx, arriving, body, keep)
	if err != nil {
		s.dismiss(body)
		return explain(ctx, err)
	}
	return nil
}

func (s *Service) Open(ctx context.Context, id uuid.UUID) (*os.File, error) {
	return s.openFile(ctx, id)
}

func (s *Service) Discard(ids ...uuid.UUID) {
	for _, id := range ids {
		s.removeContent(id)
	}
}

func (s *Service) receiveContent(ctx context.Context, arriving core.Arriving, body *incoming, keep func(ctx context.Context, content *os.File, received core.Received) error) error {
	switch {
	case body.settled, body.length == 0:
		return errNoContent
	case body.length < 0:
		return errNoLength
	case body.length > arriving.AtMost:
		return errTooLarge
	}
	root, err := s.admitContent(ctx, arriving.ID, body.length)
	if err != nil {
		return err
	}
	defer root.Close()
	defer s.settleContent(arriving.ID)
	err = s.takeContent(ctx, root, arriving.ID, body, keep)
	if err != nil {
		err = errors.Join(err, removeContent(root, arriving.ID))
	}
	return err
}

func (s *Service) admitContent(ctx context.Context, id uuid.UUID, size int64) (*os.Root, error) {
	s.admission.Lock()
	defer s.admission.Unlock()
	root, err := s.disk.open()
	if err != nil {
		return nil, err
	}
	if err := s.prepareContent(ctx, root, id, size); err != nil {
		return nil, errors.Join(err, root.Close())
	}
	s.receiving[id] = true
	return root, nil
}

func (s *Service) expect(id uuid.UUID) {
	s.admission.Lock()
	defer s.admission.Unlock()
	s.receiving[id] = true
}

func (s *Service) prepareContent(ctx context.Context, root *os.Root, id uuid.UUID, size int64) error {
	claimed, err := s.claim(ctx, root)
	if err != nil {
		return err
	}
	if !claimed {
		return errAway
	}
	unfinished, err := s.unfinished(ctx)
	if err != nil {
		return err
	}
	if err := s.makeRoom(ctx, root, size, unfinished.Promised); err != nil {
		return err
	}
	return createContent(root, id)
}

func (s *Service) settleContent(id uuid.UUID) {
	s.admission.Lock()
	defer s.admission.Unlock()
	delete(s.receiving, id)
}

func (s *Service) takeContent(ctx context.Context, root *os.Root, id uuid.UUID, body *incoming, keep func(ctx context.Context, content *os.File, received core.Received) error) error {
	content, err := root.OpenFile(id.String(), os.O_RDWR, contentMode)
	if err != nil {
		return fmt.Errorf("open the content: %w", err)
	}
	defer content.Close()
	digest := sha256.New()
	copied, err := body.copyTo(ctx, content, digest, body.length, s.idle)
	switch {
	case errors.Is(err, errChunkTooLong):
		return errTooLarge
	case errors.Is(err, syscall.ENOSPC):
		return errNoRoom
	case err != nil:
		return err
	case copied.received != nil, copied.written != body.length:
		return interruption(ctx, copied.received)
	}
	if err := content.Sync(); err != nil {
		return fmt.Errorf("flush the content: %w", err)
	}
	if _, err := content.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("find the start of the content: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), saveTimeout)
	defer cancel()
	return keep(ctx, content, core.Received{SizeBytes: copied.written, SHA256: digest.Sum(nil)})
}

func (s *Service) hasContents(ctx context.Context) (bool, error) {
	known, err := s.queries.HasFiles(ctx)
	if err != nil {
		return false, fmt.Errorf("look for files: %w", err)
	}
	for _, owner := range s.owners {
		if known {
			break
		}
		contents, err := owner.ListContents(ctx, uuid.Nil, 1)
		if err != nil {
			return false, fmt.Errorf("look for other contents: %w", err)
		}
		known = len(contents) > 0
	}
	return known, nil
}

func (s *Service) knownContents(ctx context.Context, ids []uuid.UUID) ([]uuid.UUID, error) {
	known, err := s.queries.FindFileIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("look up the stored files: %w", err)
	}
	for _, owner := range s.owners {
		owned, err := owner.KnownContents(ctx, ids)
		if err != nil {
			return nil, fmt.Errorf("look up other contents: %w", err)
		}
		known = append(known, owned...)
	}
	return known, nil
}

func (s *Service) forgetLostContents(ctx context.Context, root *os.Root) error {
	for _, owner := range s.owners {
		for after := uuid.Nil; ; {
			ids, err := owner.ListContents(ctx, after, sweepBatch)
			if err != nil {
				return fmt.Errorf("list other contents: %w", err)
			}
			if len(ids) == 0 {
				break
			}
			for _, id := range ids {
				if err := s.forgetContentIfLost(ctx, root, owner, id); err != nil {
					return err
				}
			}
			after = ids[len(ids)-1]
		}
	}
	return nil
}

func (s *Service) forgetContentIfLost(ctx context.Context, root *os.Root, owner core.ContentOwner, id uuid.UUID) error {
	_, err := root.Stat(id.String())
	if err == nil {
		return nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("look for the content: %w", err)
	}
	if err := owner.ForgetContent(ctx, id); err != nil {
		return fmt.Errorf("forget a lost content: %w", err)
	}
	s.dependencies.Logger.Warn("forgot a content that is gone", "content", id)
	return nil
}
