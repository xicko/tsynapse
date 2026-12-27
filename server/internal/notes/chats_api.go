package notes

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/notes/store"
)

type DeviceChat struct {
	DeviceID      string `json:"deviceId" doc:"The other device"`
	DeviceName    string `json:"deviceName"`
	TakesMessages bool   `json:"takesMessages" doc:"Whether the calling device can write to it: the hub has a way to show it a message, or it has written to the calling device before. Always false for a device that left the tailnet"`
	Latest        *Note  `json:"latest,omitempty" doc:"The last message. Absent when the two have written nothing yet"`
}

type DeviceChatList struct {
	Items []DeviceChat `json:"items" nullable:"false"`
}

type ReceivedInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
	Body     struct {
		NoteIDs []string `json:"noteIds" minItems:"1" maxItems:"100" nullable:"false" format:"uuid" doc:"One that does not exist any more, or that is not from this device to the calling one, is passed over"`
	}
}

func registerChats(api huma.API, s *Service) {
	huma.Register(api, core.Operation("list-chats", http.MethodGet, "/chats", tag, "List the devices that the calling device has messages with, the last used first, and then the others that it can write to", http.StatusOK), s.chats)
	huma.Register(api, core.Operation("note-received", http.MethodPut, "/chats/{deviceId}/received", tag, "Say which messages of this device have arrived on the calling one", http.StatusNoContent), s.received)
}

func (s *Service) chats(ctx context.Context, _ *core.Empty) (*core.Output[DeviceChatList], error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return nil, errNoCaller
	}
	items, err := s.listChats(ctx, caller)
	if err != nil {
		return nil, err
	}
	return &core.Output[DeviceChatList]{Body: DeviceChatList{Items: items}}, nil
}

func (s *Service) received(ctx context.Context, input *ReceivedInput) (*core.Empty, error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return nil, errNoCaller
	}
	ids := make([]uuid.UUID, 0, len(input.Body.NoteIDs))
	for _, text := range input.Body.NoteIDs {
		id, err := uuid.Parse(text)
		if err != nil {
			return nil, invalid("body.noteIds", "expected ids of messages")
		}
		ids = append(ids, id)
	}
	return nil, s.noteReceived(ctx, caller, storable(input.DeviceID), ids)
}

func (s *Service) listDirect(ctx context.Context, caller identity.Caller, otherID string, page core.PageInput) (*core.Output[core.Page[Note]], error) {
	if otherID == caller.DeviceID {
		return nil, invalid("query.with", "must be another device")
	}
	before, err := core.DecodeCursor(page.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := s.direct(ctx, caller, otherID, before, int64(page.Limit)+1)
	if err != nil {
		return nil, err
	}
	listed := core.NewPage(rows, page.Limit, toDirectNote, func(row store.NotesDirect) uuid.UUID { return row.ID })
	return &core.Output[core.Page[Note]]{Body: listed}, nil
}

func invalid(location, message string) error {
	return huma.Error422UnprocessableEntity("validation failed", &huma.ErrorDetail{Location: location, Message: message})
}

func toDirectNote(row store.NotesDirect) Note {
	return Note{
		ID:          row.ID.String(),
		DeviceID:    row.DeviceID,
		DeviceName:  row.DeviceName,
		RecipientID: row.RecipientID,
		Body:        row.Body,
		CreatedAt:   row.CreatedAt,
		DeliveredAt: row.DeliveredAt,
	}
}
