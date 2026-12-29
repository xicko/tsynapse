package terminals

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
)

var errReused = huma.Error409Conflict("this Idempotency-Key belongs to another terminal")

func (s *Service) openOnce(ctx context.Context, owner string, input *OpenTerminalInput) (Terminal, error) {
	if input.IdempotencyKey == "" {
		return s.openAs(ctx, owner, input)
	}
	answer := s.repeats.DoChan(owner+"\n"+input.IdempotencyKey, func() (any, error) {
		goesOn := context.WithoutCancel(ctx)
		if err := s.restored(goesOn); err != nil {
			return nil, err
		}
		if known := s.openedWith(owner, input.IdempotencyKey); known != nil {
			return known.describe(), nil
		}
		return s.openAs(goesOn, owner, input)
	})
	select {
	case <-ctx.Done():
		return Terminal{}, ctx.Err()
	case result := <-answer:
		opened, isOpen := result.Val.(Terminal)
		if result.Err != nil || !isOpen {
			return Terminal{}, result.Err
		}
		if !input.asksFor(opened) {
			return Terminal{}, errReused
		}
		return opened, nil
	}
}

func (s *Service) openAs(ctx context.Context, owner string, input *OpenTerminalInput) (Terminal, error) {
	wanted, err := s.wishFor(ctx, input)
	if err != nil {
		return Terminal{}, err
	}
	if err := s.needPhoneToOpen(ctx, wanted); err != nil {
		return Terminal{}, err
	}
	return s.open(ctx, owner, wanted)
}

func (s *Service) openedWith(owner, key string) *session {
	for _, known := range s.all() {
		if known.owner == owner && known.key == key {
			return known
		}
	}
	return nil
}

func (i *OpenTerminalInput) asksFor(opened Terminal) bool {
	if i.Body.DeviceID != "" {
		return opened.DeviceID == i.Body.DeviceID
	}
	return opened.DeviceID == "" && opened.NodeID == i.Body.NodeID && opened.Directory == i.Body.Directory
}
