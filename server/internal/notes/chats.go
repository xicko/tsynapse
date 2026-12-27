package notes

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/notes/store"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	abandonedAfter = 90 * 24 * time.Hour
	cleanInterval  = 24 * time.Hour
	tailnetIsKnown = time.Hour
)

var errTakesNone = core.Problem(http.StatusConflict, "notes:takes-none", "this device cannot show messages. Open the tsynapse app there once")

func (s *Service) UseScreens(screens core.MessageScreens) {
	s.screens = screens
}

func (s *Service) direct(ctx context.Context, caller identity.Caller, otherID string, before uuid.UUID, limit int64) ([]store.NotesDirect, error) {
	rows, err := s.queries.ListDirectNotes(ctx, store.ListDirectNotesParams{CallerID: caller.DeviceID, OtherID: otherID, Before: before, RowLimit: limit})
	if err != nil {
		return nil, fmt.Errorf("list the messages of a chat: %w", err)
	}
	return rows, nil
}

func (s *Service) listChats(ctx context.Context, caller identity.Caller) ([]DeviceChat, error) {
	rows, err := s.queries.ListChats(ctx, caller.DeviceID)
	if err != nil {
		return nil, fmt.Errorf("list the chats of a device: %w", err)
	}
	devices, err := s.devices.List(ctx)
	if err != nil {
		return nil, err
	}
	screens, err := s.screens.ShowMessages(ctx)
	if err != nil {
		return nil, err
	}
	known := make(map[string]core.Device, len(devices))
	for _, device := range devices {
		known[device.ID] = device
	}
	chats := make([]DeviceChat, 0, len(devices))
	for _, row := range rows {
		otherID, name := otherSide(row.NotesDirect, caller)
		device, isThere := known[otherID]
		delete(known, otherID)
		latest := toDirectNote(row.NotesDirect)
		chats = append(chats, DeviceChat{
			DeviceID:      otherID,
			DeviceName:    cmp.Or(device.Name, name),
			TakesMessages: isThere && (row.HasHeard || takesMessages(device, screens)),
			Latest:        &latest,
		})
	}
	return append(chats, unused(known, caller, screens)...), nil
}

func unused(devices map[string]core.Device, caller identity.Caller, screens []string) []DeviceChat {
	var chats []DeviceChat
	for _, device := range devices {
		if device.ID != caller.DeviceID && takesMessages(device, screens) {
			chats = append(chats, DeviceChat{DeviceID: device.ID, DeviceName: device.Name, TakesMessages: true})
		}
	}
	slices.SortFunc(chats, func(a, b DeviceChat) int {
		return cmp.Or(strings.Compare(a.DeviceName, b.DeviceName), strings.Compare(a.DeviceID, b.DeviceID))
	})
	return chats
}

func otherSide(note store.NotesDirect, caller identity.Caller) (deviceID, name string) {
	if note.DeviceID == caller.DeviceID {
		return note.RecipientID, note.RecipientName
	}
	return note.DeviceID, note.DeviceName
}

func takesMessages(device core.Device, screens []string) bool {
	return device.ReceivesChats || slices.Contains(screens, device.ID)
}

func (s *Service) sendTo(ctx context.Context, caller identity.Caller, recipientID, body, key string) (store.NotesDirect, error) {
	if recipientID == caller.DeviceID {
		return store.NotesDirect{}, invalid("body.recipientId", "must be another device")
	}
	if key != "" {
		stored, err := s.repeatedDirect(ctx, caller, recipientID, body, key)
		if !errors.Is(err, pgx.ErrNoRows) {
			return stored, err
		}
	}
	recipient, err := s.recipient(ctx, caller, recipientID)
	if err != nil {
		return store.NotesDirect{}, err
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
	defer cancel()
	parameters := store.CreateDirectNoteParams{
		DeviceID:      caller.DeviceID,
		DeviceName:    caller.DeviceName,
		RecipientID:   recipient.ID,
		RecipientName: recipient.Name,
		Body:          body,
		CreatedAt:     s.now(),
	}
	if key != "" {
		parameters.IdempotencyKey = &key
	}
	note, err := s.queries.CreateDirectNote(ctx, parameters)
	if errors.Is(err, pgx.ErrNoRows) {
		return s.repeatedDirect(ctx, caller, recipientID, body, key)
	}
	if err != nil {
		return store.NotesDirect{}, fmt.Errorf("store a message for one device: %w", err)
	}
	s.events.Publish(events.NoteCreated, directData(note))
	if err := s.push.Send(ctx, directMessage(note, core.CallerName(ctx, s.devices, caller))); err != nil {
		s.logger.Error("a message for one device was not pushed", "note", note.ID, "error", err)
	}
	return note, nil
}

func (s *Service) repeatedDirect(ctx context.Context, caller identity.Caller, recipientID, body, key string) (store.NotesDirect, error) {
	note, err := s.queries.GetRepeatedDirectNote(ctx, store.GetRepeatedDirectNoteParams{DeviceID: caller.DeviceID, IdempotencyKey: key})
	if err != nil {
		return store.NotesDirect{}, fmt.Errorf("look for the message with the same idempotency key: %w", err)
	}
	if note.Body != body || note.RecipientID != recipientID {
		return store.NotesDirect{}, errReused
	}
	return note, nil
}

func (s *Service) recipient(ctx context.Context, caller identity.Caller, recipientID string) (core.Device, error) {
	recipient, err := s.devices.Find(ctx, recipientID)
	if errors.Is(err, core.ErrNotFound) {
		return core.Device{}, invalid("body.recipientId", "must be a device of the tailnet")
	}
	if err != nil {
		return core.Device{}, err
	}
	screens, err := s.screens.ShowMessages(ctx)
	if err != nil {
		return core.Device{}, err
	}
	if takesMessages(recipient, screens) {
		return recipient, nil
	}
	hasHeard, err := s.queries.HasHeardFrom(ctx, store.HasHeardFromParams{CallerID: caller.DeviceID, OtherID: recipientID})
	if err != nil {
		return core.Device{}, fmt.Errorf("look whether a device has written before: %w", err)
	}
	if !hasHeard {
		return core.Device{}, errTakesNone
	}
	return recipient, nil
}

func (s *Service) removeDirect(ctx context.Context, caller identity.Caller, id uuid.UUID) (bool, error) {
	note, err := s.queries.DeleteDirectNote(ctx, store.DeleteDirectNoteParams{ID: id, CallerID: caller.DeviceID})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("delete a message for one device: %w", err)
	}
	s.events.Publish(events.NoteDeleted, directData(note))
	s.push.Withdraw(pushKey(id))
	return true, nil
}

func (s *Service) noteReceived(ctx context.Context, caller identity.Caller, senderID string, ids []uuid.UUID) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
	defer cancel()
	arrived, err := s.queries.NoteDelivered(ctx, store.NoteDeliveredParams{Ids: ids, SenderID: senderID, CallerID: caller.DeviceID, DeliveredAt: s.now()})
	if err != nil {
		return fmt.Errorf("note which messages arrived: %w", err)
	}
	if len(arrived) == 0 {
		return nil
	}
	newest := slices.MaxFunc(arrived, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) })
	s.events.Publish(events.NoteDelivered, events.NoteData{NoteID: newest.String(), DeviceID: senderID, RecipientID: caller.DeviceID})
	return nil
}

func (s *Service) cleanEvery(ctx context.Context, first, interval time.Duration) {
	timer := time.NewTimer(first)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		if err := s.clean(ctx); err != nil && ctx.Err() == nil {
			s.logger.Error("chats of devices that are gone stay in the database", "error", err)
		}
		timer.Reset(interval)
	}
}

func (s *Service) clean(ctx context.Context) error {
	deleted, err := s.queries.DeleteAbandonedChats(ctx, s.now().Add(-abandonedAfter))
	if err != nil {
		return fmt.Errorf("delete the chats of devices that are gone: %w", err)
	}
	if deleted > 0 {
		s.logger.Info("deleted the messages of devices that are gone", "count", deleted)
	}
	return nil
}

func directData(note store.NotesDirect) events.NoteData {
	return events.NoteData{NoteID: note.ID.String(), DeviceID: note.DeviceID, RecipientID: note.RecipientID}
}

func directMessage(note store.NotesDirect, sender string) core.Message {
	return core.Message{
		Title:        wording.AsIs(sender),
		Body:         wording.AsIs(shorten.To(strings.TrimSpace(note.Body), pushTextLimit)),
		Category:     core.CategoryNote,
		Key:          pushKey(note.ID),
		Bundle:       pushBundle + ":" + note.DeviceID,
		Urgent:       true,
		OnlyPushed:   true,
		OnlyDeviceID: note.RecipientID,
		ExpiresAt:    note.CreatedAt.Add(toldFor),
		Data:         map[string]string{"noteId": note.ID.String(), "deviceId": note.DeviceID, "chatWith": note.DeviceID},
	}
}
