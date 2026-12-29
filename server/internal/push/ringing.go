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
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	ringAction = "device.ring"
	ringKey    = "ring:"
	ringData   = "ring"
	ringSound  = "sound"
	ringLight  = "light"
	ringsFor   = 2 * time.Minute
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
	caller, _ := identity.FromContext(ctx)
	title := wording.Say("%s looks for this phone", core.CallerName(ctx, s.dependencies.Devices, caller))
	return nil, s.askToRing(ctx, input.DeviceID, title, input.Body.Silently)
}

func (s *Service) Ring(ctx context.Context, deviceID string, title wording.Text) error {
	return s.askToRing(ctx, deviceID, title, false)
}

func (s *Service) askToRing(ctx context.Context, deviceID string, title wording.Text, silently bool) error {
	err := s.sendRing(ctx, deviceID, title, silently)
	outcome := core.Succeeded
	if err != nil {
		outcome = core.Failed
	}
	if recorded := s.dependencies.Audit.Record(context.WithoutCancel(ctx), ringAction, deviceID, outcome); recorded != nil {
		s.dependencies.Logger.Error("record that a device was asked to ring", "device", deviceID, "error", recorded)
	}
	return err
}

func (s *Service) ReachesApp(ctx context.Context, deviceID string) (bool, error) {
	phones, err := s.queries.ListPushTokens(ctx, store.ListPushTokensParams{Providers: []string{providerFCM}, OnlyDeviceID: deviceID, AlsoWithoutAccess: true})
	if err != nil {
		return false, fmt.Errorf("find the app on a device: %w", err)
	}
	return s.dependencies.Config.FCMCredentialsFile != "" && slices.ContainsFunc(phones, func(phone store.ListPushTokensRow) bool { return phone.Accepts == acceptsData }), nil
}

func (s *Service) Ringable(ctx context.Context, deviceID string) error {
	isReached, err := s.ReachesApp(ctx, deviceID)
	if err != nil {
		return err
	}
	if !isReached {
		return huma.Error409Conflict("this device cannot ring. It needs Android and the tsynapse app, opened there once")
	}
	return nil
}

func (s *Service) sendRing(ctx context.Context, deviceID string, title wording.Text, silently bool) error {
	if err := s.Ringable(ctx, deviceID); err != nil {
		return err
	}
	way, body := ringSound, wording.Say("It rings until you press Stop, or for 2 minutes")
	if silently {
		way, body = ringLight, wording.Say("Its light blinks until you press Stop, or for 2 minutes")
	}
	err := s.Send(ctx, core.Message{
		Title:        title,
		Body:         body,
		Category:     core.CategoryRing,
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
