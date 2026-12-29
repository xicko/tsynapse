package push

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/push/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	tag          = "push"
	approvalData = "approvalId"

	acceptsNotification = "notification"
	acceptsData         = "data"
)

type PushTokenInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
	Provider string `path:"provider" enum:"fcm"`
	Body     struct {
		Token     string `json:"token" minLength:"1" maxLength:"4096" writeOnly:"true"`
		Accepts   string `json:"accepts,omitempty" enum:"notification,data" doc:"What the app can show: notifications that the system draws, which is the default, or data that it draws itself"`
		ShowsWork bool   `json:"showsWork,omitempty" doc:"The app draws one lasting notification for the agents at work. Only with data. The hub then tells it what they do while one works"`
		SealKey   []byte `json:"sealKey,omitempty" writeOnly:"true" doc:"32 random bytes that the app made. Only with data. The hub then puts a seal into each message, so that the app can refuse one that is not from its hub"`
	}
}

type DeletePushTokenInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
	Provider string `path:"provider" enum:"fcm"`
}

type BroadcastInput struct {
	Body struct {
		Title  string `json:"title" minLength:"1" maxLength:"200"`
		Body   string `json:"body" minLength:"1" maxLength:"2000"`
		Urgent bool   `json:"urgent,omitempty"`
	}
}

type ReadMessage struct {
	Key string `json:"key" minLength:"1" maxLength:"200"`
	ID  string `json:"id" maxLength:"200" doc:"Which message it was. One that is older than the newest with this key takes nothing back. Empty when the device names what it read, like note:<id>, as a computer does: a message that shows several such items leaves with the last of them"`

	WithEarlier bool `json:"withEarlier,omitempty" doc:"With an empty id: also everything older that the same message shows, like the lines of a chat above the one that was opened"`
}

type ReadMessagesInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
	Body     struct {
		Items []ReadMessage `json:"items" nullable:"false" minItems:"1" maxItems:"100"`
	}
}

func (s *Service) Register(parent huma.API, _ chi.Router) {
	api := discreetAPI{Group: huma.NewGroup(parent)}
	huma.Register(api, core.Operation("put-push-token", http.MethodPut, "/devices/{deviceId}/push-tokens/{provider}", tag, "Store the calling device push token", http.StatusNoContent), s.putToken)
	huma.Register(api, core.Operation("delete-push-token", http.MethodDelete, "/devices/{deviceId}/push-tokens/{provider}", tag, "Forget the calling device push token", http.StatusNoContent), s.deleteToken)
	s.registerBark(api)
	huma.Register(api, core.Operation("read-messages", http.MethodPost, "/devices/{deviceId}/read-messages", tag, "Say which push messages were opened or removed on the calling device, so that they leave the others", http.StatusNoContent), s.read)
	huma.Register(api, core.Operation("list-unread-messages", http.MethodGet, "/devices/{deviceId}/unread-messages", tag, "List the messages that the calling phone should show: sent to it, still useful, and neither read nor taken back. For a phone that Firebase tells that it threw messages away", http.StatusOK), s.listUnread)
	huma.Register(api, core.Operation("list-withdrawn-messages", http.MethodGet, "/withdrawn-messages", tag, "List which messages were read, answered or deleted in the last 7 days, so that a computer takes them away, newest first", http.StatusOK), s.listWithdrawn)
	huma.Register(api, core.Operation("list-announcements", http.MethodGet, "/announcements", tag, "List the push messages that no other list has, such as device alerts and problems, so that a computer can show them, as long as they are useful, newest first", http.StatusOK), s.listAnnouncements)
	huma.Register(api, core.Operation("test-push", http.MethodPost, "/devices/{deviceId}/push-tests", tag, "Send a test message to the calling device, and say why when that fails", http.StatusNoContent), s.test)
	huma.Register(api, core.Operation("broadcast", http.MethodPost, "/broadcasts", tag, "Send a push message to every device", http.StatusAccepted), s.broadcast)
	huma.Register(api, core.Operation("list-message-computers", http.MethodGet, "/message-computers", tag, "List the computers that show messages, so that a page can be opened there", http.StatusOK), s.listComputers)
	huma.Register(api, core.Operation("open-page", http.MethodPost, "/devices/{deviceId}/opened-pages", tag, "Offer a web page on one computer, where a press on the message opens it", http.StatusAccepted), s.openPage)
	huma.Register(api, core.Operation("ring-device", http.MethodPost, "/devices/{deviceId}/ring", tag, "Let an Android phone ring at alarm volume, or blink, for up to 2 minutes, so that somebody finds it", http.StatusAccepted), s.ring)
	huma.Register(api, core.Operation("stop-ringing", http.MethodDelete, "/devices/{deviceId}/ring", tag, "Stop a phone that rings or blinks", http.StatusNoContent), s.stopRinging)
	huma.Register(api, core.Operation("tell-finished-command", http.MethodPost, "/finished-commands", tag, "Tell every device that a command on the calling computer has ended", http.StatusAccepted), s.tellFinished)
}

func (s *Service) putToken(ctx context.Context, input *PushTokenInput) (*core.Empty, error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	if strings.ContainsFunc(input.Body.Token, notInToken) {
		return nil, huma.Error422UnprocessableEntity("the token may only contain visible ASCII characters")
	}
	if size := len(input.Body.SealKey); size != 0 && size != sealKeySize {
		return nil, huma.Error422UnprocessableEntity(fmt.Sprintf("the key for the seal has %d bytes", sealKeySize))
	}
	saved := store.SavePushTokenParams{
		DeviceID:  input.DeviceID,
		Provider:  input.Provider,
		Token:     input.Body.Token,
		Accepts:   cmp.Or(input.Body.Accepts, acceptsNotification),
		ShowsWork: input.Body.ShowsWork,
		SealKey:   input.Body.SealKey,
	}
	if err := s.saveToken(ctx, saved); err != nil {
		return nil, err
	}
	return nil, nil
}

func (s *Service) deleteToken(ctx context.Context, input *DeletePushTokenInput) (*core.Empty, error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	err := s.queries.DeletePushToken(ctx, store.DeletePushTokenParams{DeviceID: input.DeviceID, Provider: input.Provider})
	if err != nil {
		return nil, fmt.Errorf("delete a push token: %w", err)
	}
	return nil, nil
}

func (s *Service) read(ctx context.Context, input *ReadMessagesInput) (*core.Empty, error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	var keys, items, opened []string
	for _, item := range input.Body.Items {
		if item.ID == "" && item.WithEarlier {
			opened = append(opened, item.Key)
		}
		switch {
		case s.ledger.asks(item.Key):
		case item.ID == "" && item.WithEarlier:
			items = append(items, s.ledger.through(item.Key)...)
		case item.ID == "":
			items = append(items, item.Key)
		case s.ledger.read(input.DeviceID, item.Key, item.ID):
			keys = append(keys, item.Key)
		}
	}
	s.takeBack(keys, nil)
	s.Withdraw(items...)
	return nil, s.opened(ctx, opened)
}

func (s *Service) broadcast(ctx context.Context, input *BroadcastInput) (*core.Empty, error) {
	if !s.configured() {
		connected, err := s.barks(ctx, "")
		if err != nil {
			return nil, err
		}
		if len(connected) == 0 {
			return nil, huma.Error503ServiceUnavailable("push messages are not set up on this hub")
		}
	}
	err := s.Send(ctx, core.Message{
		Title:      wording.AsIs(input.Body.Title),
		Body:       wording.AsIs(input.Body.Body),
		Category:   core.CategoryBroadcast,
		Urgent:     input.Body.Urgent,
		OnlyPushed: true,
	})
	if errors.Is(err, errQueueFull) || errors.Is(err, errStopped) {
		return nil, huma.Error503ServiceUnavailable(err.Error())
	}
	return nil, err
}

func notInToken(character rune) bool {
	return character <= ' ' || character > '~'
}
