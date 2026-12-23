package push

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	trialCategory = "test"
	trialKey      = "test"
	trialFor      = 5 * time.Minute
	trialPatience = 20 * time.Second
)

type PushTestInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
}

func (s *Service) test(ctx context.Context, input *PushTestInput) (*core.Empty, error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	switch {
	case s.keysProblem != nil:
		return nil, huma.Error409Conflict("The hub does not know which Firebase key to use. Its credentials folder cannot be read or holds several keys.")
	case s.dependencies.Config.FCMCredentialsFile == "":
		return nil, huma.Error409Conflict("The hub has no Firebase key yet. The setup guide of the hub says how to add one.")
	}
	sender := s.fcm.Load()
	if sender == nil {
		return nil, huma.Error503ServiceUnavailable("The hub is just starting. Try again in a moment.")
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	now := s.dependencies.Now()
	outgoing := message{id: id.String(), Message: core.Message{
		Title:     "Test message",
		Body:      "Messages of the hub reach this device.",
		Category:  trialCategory,
		Key:       trialKey,
		Urgent:    true,
		ExpiresAt: now.Add(trialFor),
	}}
	limited, cancel := context.WithTimeout(ctx, trialPatience)
	defer cancel()
	direct := &courier{fcm: sender, queries: s.queries, logger: s.dependencies.Logger, now: s.dependencies.Now, shelf: newShelf()}
	err = direct.sendToDevice(limited, input.DeviceID, outgoing)
	s.outcomes.note(providerFCM, err, now)
	return nil, whyNotSent(err)
}

func whyNotSent(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, errNoToken) {
		return huma.Error409Conflict("The hub does not have the push address of this device. Close the app, open it again and wait a moment.")
	}
	var failed *failure
	if !errors.As(err, &failed) || failed.provider == providerStore {
		return err
	}
	switch failed.code {
	case fcmUnregistered:
		return huma.Error409Conflict("Firebase no longer knows this device. Close the app, open it again and wait a moment.")
	case fcmOtherProject:
		return huma.Error409Conflict("The app and the key of the hub belong to different Firebase projects. Use a key of the project that the app was built with.")
	}
	if _, meaning := saidAboutTheWay(err); meaning == saysItIsRefused {
		return huma.Error409Conflict("Firebase refuses the key of the hub. " + newKeyAction)
	}
	if failed.status == http.StatusTooManyRequests {
		return huma.Error503ServiceUnavailable("Firebase has too much to do. Try again in a minute.")
	}
	if failed.temporary() {
		return huma.Error503ServiceUnavailable("The hub does not reach Firebase. Look whether it reaches the internet.")
	}
	return huma.Error502BadGateway("Firebase did not take the message: " + failed.Error())
}
