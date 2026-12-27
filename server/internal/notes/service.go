package notes

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/notes/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	finishTimeout = 10 * time.Second
	pushTextLimit = 200
	pushCategory  = "note"
	pushBundle    = "chat"
)

var (
	errReused   = huma.Error409Conflict("this Idempotency-Key belongs to another message")
	errNoCaller = huma.Error401Unauthorized("the caller is unknown")
)

type Service struct {
	queries *store.Queries
	events  events.Publisher
	push    core.Push
	devices core.Devices
	screens core.MessageScreens
	logger  *slog.Logger
	now     func() time.Time
}

func New(dependencies core.Dependencies) *Service {
	return &Service{
		queries: store.New(dependencies.Database),
		events:  dependencies.Events,
		push:    dependencies.Push,
		devices: dependencies.Devices,
		logger:  dependencies.Logger,
		now:     dependencies.Now,
	}
}

func (s *Service) Run(ctx context.Context) error {
	s.cleanEvery(ctx, tailnetIsKnown, cleanInterval)
	return ctx.Err()
}

func (s *Service) send(ctx context.Context, caller identity.Caller, body, key string) (store.Note, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
	defer cancel()
	parameters := store.CreateNoteParams{
		DeviceID:   caller.DeviceID,
		DeviceName: caller.DeviceName,
		Body:       body,
		CreatedAt:  s.now(),
	}
	if key != "" {
		parameters.IdempotencyKey = &key
	}
	note, err := s.queries.CreateNote(ctx, parameters)
	if errors.Is(err, pgx.ErrNoRows) {
		return s.repeated(ctx, caller, body, key)
	}
	if err != nil {
		return store.Note{}, fmt.Errorf("store a note: %w", err)
	}
	s.events.Publish(events.NoteCreated, events.NoteData{NoteID: note.ID.String(), DeviceID: note.DeviceID})
	if err := s.push.Send(ctx, pushMessage(note, core.CallerName(ctx, s.devices, caller))); err != nil {
		s.logger.Error("a note was not pushed", "note", note.ID, "error", err)
	}
	return note, nil
}

func (s *Service) repeated(ctx context.Context, caller identity.Caller, body, key string) (store.Note, error) {
	note, err := s.queries.GetRepeatedNote(ctx, store.GetRepeatedNoteParams{DeviceID: caller.DeviceID, IdempotencyKey: key})
	if err != nil {
		return store.Note{}, fmt.Errorf("look for the note with the same idempotency key: %w", err)
	}
	if note.Body != body {
		return store.Note{}, errReused
	}
	return note, nil
}

func (s *Service) remove(ctx context.Context, caller identity.Caller, id uuid.UUID) (bool, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
	defer cancel()
	deleted, err := s.queries.DeleteNote(ctx, id)
	if err != nil {
		return false, fmt.Errorf("delete a note: %w", err)
	}
	if deleted == 0 {
		return s.removeDirect(ctx, caller, id)
	}
	s.events.Publish(events.NoteDeleted, events.NoteData{NoteID: id.String()})
	s.push.Withdraw(pushKey(id))
	return true, nil
}

func pushKey(id uuid.UUID) string {
	return "note:" + id.String()
}

func pushMessage(note store.Note, sender string) core.Message {
	return core.Message{
		Title:           wording.AsIs(sender),
		Body:            wording.AsIs(shortened(strings.TrimSpace(note.Body), pushTextLimit)),
		Category:        pushCategory,
		Key:             pushKey(note.ID),
		Bundle:          pushBundle,
		Urgent:          true,
		OnComputers:     true,
		Data:            map[string]string{"noteId": note.ID.String(), "deviceId": note.DeviceID},
		ExcludeDeviceID: note.DeviceID,
	}
}

func storable(text string) string {
	return strings.ReplaceAll(strings.ToValidUTF8(text, "\uFFFD"), "\x00", "")
}

func shortened(text string, limit int) string {
	characters := []rune(text)
	if len(characters) <= limit {
		return text
	}
	return string(characters[:limit-1]) + "…"
}
