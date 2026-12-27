package clipboard

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/clipboard/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/secrecy"
)

const (
	mostPins    = 50
	fullProblem = "pins-full"
)

var errFull = core.Problem(http.StatusConflict, fullProblem, fmt.Sprintf("At most %d texts can be pinned. Remove one first.", mostPins))

type PinnedClip struct {
	ID         string    `json:"id" format:"uuid"`
	DeviceID   string    `json:"deviceId" doc:"Where it was copied"`
	DeviceName string    `json:"deviceName"`
	Text       string    `json:"text"`
	PinnedAt   time.Time `json:"pinnedAt"`
}

type PinPathInput struct {
	PinID string `path:"pinId" format:"uuid"`
}

type pinned struct {
	CacheControl string `header:"Cache-Control"`
	Location     string `header:"Location"`
	Body         PinnedClip
}

func (s *Service) registerPins(api huma.API) {
	huma.Register(api, core.Operation("list-pinned-clips", http.MethodGet, "/clips/pins", tag, "List what the caller pinned, newest first. It is there although the shared clipboard is off", http.StatusOK), s.listPins)
	huma.Register(api, core.Operation("pin-clip", http.MethodPost, "/clips/{clipId}/pin", tag, "Keep a copied text in the database until it is removed", http.StatusCreated), s.pin)
	huma.Register(api, core.Operation("unpin-clip", http.MethodDelete, "/clips/pins/{pinId}", tag, "Remove a pinned text from the database", http.StatusNoContent), s.unpin)
}

func (s *Service) listPins(ctx context.Context, input *core.PageInput) (*output[core.Page[PinnedClip]], error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := s.pins.ListPins(ctx, store.ListPinsParams{Login: owner.Login, Before: before, RowLimit: int64(input.Limit) + 1})
	if err != nil {
		return nil, fmt.Errorf("list the pinned texts: %w", err)
	}
	page := core.NewPage(rows, input.Limit, toPin, func(row store.ClipPin) uuid.UUID { return row.ID })
	return &output[core.Page[PinnedClip]]{CacheControl: neverStored, Body: page}, nil
}

func (s *Service) pin(ctx context.Context, input *PathInput) (*pinned, error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := s.allowed(ctx); err != nil {
		return nil, err
	}
	found, err := s.findClip(owner, input)
	if err != nil {
		return nil, err
	}
	if err := mayBeStored(found); err != nil {
		return nil, err
	}
	kept, err := s.store(ctx, owner.Login, found)
	if err != nil {
		return nil, err
	}
	shown := toPin(kept)
	return &pinned{CacheControl: neverStored, Location: httpx.BasePath + "/clips/pins/" + shown.ID, Body: shown}, nil
}

func (s *Service) findClip(owner identity.Caller, input *PathInput) (clip, error) {
	id, err := uuid.Parse(input.ClipID)
	if err != nil {
		return clip{}, errGone()
	}
	found, exists := s.shelf.find(owner.Login, id, s.now())
	if !exists {
		return clip{}, errGone()
	}
	return found, nil
}

func mayBeStored(one clip) error {
	if one.picture != nil {
		return huma.Error422UnprocessableEntity("a picture cannot be pinned")
	}
	kind := secrecy.Guess(one.text)
	if one.sensitive && kind == secrecy.Nothing {
		kind = secrecy.Password
	}
	if kind != secrecy.Nothing {
		return errSecret(kind, "clipId", "This looks like "+nameOf(kind)+", so it cannot be pinned.")
	}
	if strings.ContainsRune(one.text, 0) {
		return huma.Error422UnprocessableEntity("this text has a character that the database cannot keep")
	}
	return nil
}

func (s *Service) store(ctx context.Context, login string, one clip) (store.ClipPin, error) {
	created, err := s.pins.CreatePin(ctx, store.CreatePinParams{
		Login: login, DeviceID: one.deviceID, DeviceName: one.deviceName, Text: one.text, PinnedAt: s.now(), Most: mostPins,
	})
	if err == nil {
		s.tell()
		return created, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return store.ClipPin{}, fmt.Errorf("pin a text: %w", err)
	}
	known, err := s.pins.FindPin(ctx, store.FindPinParams{Login: login, Text: one.text})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.ClipPin{}, errFull
	}
	if err != nil {
		return store.ClipPin{}, fmt.Errorf("find a pinned text: %w", err)
	}
	return known, nil
}

func (s *Service) unpin(ctx context.Context, input *PinPathInput) (*core.Empty, error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	id, err := uuid.Parse(input.PinID)
	if err != nil {
		return nil, errGone()
	}
	removed, err := s.pins.DeletePin(ctx, store.DeletePinParams{Login: owner.Login, ID: id})
	if err != nil {
		return nil, fmt.Errorf("remove a pinned text: %w", err)
	}
	if removed == 0 {
		return nil, errGone()
	}
	s.tell()
	return nil, nil
}

func toPin(row store.ClipPin) PinnedClip {
	return PinnedClip{ID: row.ID.String(), DeviceID: row.DeviceID, DeviceName: row.DeviceName, Text: row.Text, PinnedAt: row.PinnedAt}
}
