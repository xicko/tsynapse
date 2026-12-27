package push

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	trialCategory = "test"
	trialKey      = "test"
	trialFor      = 5 * time.Minute
	trialPatience = 20 * time.Second
	isStarting    = "The hub is just starting. Try again in a moment."
)

type PushTestInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
	Provider string `query:"provider" enum:"fcm,bark" default:"fcm"`
}

func (s *Service) test(ctx context.Context, input *PushTestInput) (*core.Empty, error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	now := s.dependencies.Now()
	outgoing, err := newTrial(now)
	if err != nil {
		return nil, err
	}
	outgoing.language = languageOf(ctx, s.dependencies.Devices, input.DeviceID)
	limited, cancel := context.WithTimeout(ctx, trialPatience)
	defer cancel()
	if input.Provider == providerBark {
		return nil, s.testBark(limited, input.DeviceID, outgoing)
	}
	switch {
	case s.keysProblem != nil:
		return nil, huma.Error409Conflict("The hub does not know which Firebase key to use. Its credentials folder cannot be read or holds several keys.")
	case s.dependencies.Config.FCMCredentialsFile == "":
		return nil, huma.Error409Conflict("The hub has no Firebase key yet. The setup guide of the hub says how to add one.")
	}
	sender := s.fcm.Load()
	if sender == nil {
		return nil, huma.Error503ServiceUnavailable(isStarting)
	}
	direct := &courier{fcm: sender, queries: s.queries, logger: s.dependencies.Logger, now: s.dependencies.Now, pace: s.pace, shelf: newShelf(shelfForYielding, shelfForQuiet)}
	err = direct.sendToDevice(limited, input.DeviceID, outgoing)
	s.outcomes.note(providerFCM, err, now)
	return nil, whyNotSent(err)
}

func newTrial(now time.Time) (message, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return message{}, fmt.Errorf("name a test message: %w", err)
	}
	return message{id: id.String(), Message: core.Message{
		Title:     wording.Say("Test message"),
		Body:      wording.Say("Messages of the hub reach this device."),
		Category:  trialCategory,
		Key:       trialKey,
		Urgent:    true,
		ExpiresAt: now.Add(trialFor),
	}}, nil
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
		return huma.Error409Conflict(fmt.Sprintf("Firebase refuses the key of the hub. %s", newKeyAction))
	}
	if failed.status == http.StatusTooManyRequests {
		return huma.Error503ServiceUnavailable("Firebase has too much to do. Try again in a minute.")
	}
	if failed.temporary() {
		return huma.Error503ServiceUnavailable("The hub does not reach Firebase. Look whether it reaches the internet.")
	}
	return huma.Error502BadGateway(fmt.Sprintf("Firebase did not take the message: %s", failed.Error()))
}
