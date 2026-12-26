package push

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/push/store"
)

const (
	ringAction   = "device.ring"
	ringCategory = "ring"
	ringKey      = "ring:"
	ringData     = "ring"
	ringSound    = "sound"
	ringLight    = "light"
	ringsFor     = 2 * time.Minute
)

type RingDeviceInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
	Body     struct {
		Silently bool `json:"silently,omitempty" doc:"Let the light of the camera blink and make no sound"`
	}
}

type StopRingingInput struct {
	DeviceID string `path:"deviceId" maxLength:"64"`
}

func (s *Service) ring(ctx context.Context, input *RingDeviceInput) (*core.Empty, error) {
	err := s.askToRing(ctx, input.DeviceID, input.Body.Silently)
	outcome := core.Succeeded
	if err != nil {
		outcome = core.Failed
	}
	if recorded := s.dependencies.Audit.Record(context.WithoutCancel(ctx), ringAction, input.DeviceID, outcome); recorded != nil {
		s.dependencies.Logger.Error("record that a device was asked to ring", "device", input.DeviceID, "error", recorded)
	}
	return nil, err
}

func (s *Service) askToRing(ctx context.Context, deviceID string, silently bool) error {
	phones, err := s.queries.ListPushTokens(ctx, store.ListPushTokensParams{Providers: []string{providerFCM}, OnlyDeviceID: deviceID})
	if err != nil {
		return fmt.Errorf("find the app on a device: %w", err)
	}
	if s.dependencies.Config.FCMCredentialsFile == "" || !slices.ContainsFunc(phones, func(phone store.ListPushTokensRow) bool { return phone.Accepts == acceptsData }) {
		return huma.Error409Conflict("this device cannot ring. It needs Android and the tsynapse app, opened there once")
	}
	caller, _ := identity.FromContext(ctx)
	way, does := ringSound, "It rings"
	if silently {
		way, does = ringLight, "Its light blinks"
	}
	err = s.Send(ctx, core.Message{
		Title:        core.CallerName(ctx, s.dependencies.Devices, caller) + " looks for this phone",
		Body:         does + " until you press Stop, or for 2 minutes",
		Category:     ringCategory,
		Key:          ringKey + deviceID,
		Urgent:       true,
		EndsAt:       s.dependencies.Now().Add(ringsFor),
		Data:         map[string]string{ringData: way},
		OnlyDeviceID: deviceID,
	})
	if errors.Is(err, errQueueFull) || errors.Is(err, errStopped) {
		return huma.Error503ServiceUnavailable(err.Error())
	}
	return err
}

func (s *Service) stopRinging(_ context.Context, input *StopRingingInput) (*core.Empty, error) {
	s.Withdraw(ringKey + input.DeviceID)
	return nil, nil
}
