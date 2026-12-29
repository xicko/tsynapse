package devices

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	lockAppAction = "device.app.lock"
	lockAsked     = "asked"
	lockClosed    = "locked"
	lockOpen      = "open"
)

var errCannotLock = errors.New("the app of this device cannot be locked from here. It needs Android and the tsynapse app, opened there once")

type AppLock struct {
	State      string     `json:"state" enum:"asked,locked,open" doc:"asked: the phone has not answered yet, because it is off, has no internet, has no access to the hub, or has an app from before this was possible. locked: the app asks for the fingerprint or PIN of the phone. open: the phone has no screen lock, so the app stays open"`
	AskedAt    time.Time  `json:"askedAt"`
	AskedBy    string     `json:"askedBy" doc:"The name of the device on which somebody asked for it"`
	AnsweredAt *time.Time `json:"answeredAt,omitempty" doc:"When the phone answered"`
}

type AnswerAppLockInput struct {
	PathInput
	Body struct {
		Locked bool `json:"locked" doc:"False when the phone has no screen lock that the app could ask for"`
	}
}

func (s *Service) postAppLock(ctx context.Context, input *PathInput) (*core.Empty, error) {
	row, err := s.find(ctx, input.DeviceID)
	if err != nil {
		return nil, toProblem(err)
	}
	caller, _ := identity.FromContext(ctx)
	err = s.askForLock(ctx, caller, row.Device)
	outcome := core.Succeeded
	var refusal huma.StatusError
	switch {
	case errors.As(err, &refusal):
		outcome = core.Refused
	case err != nil:
		outcome = core.Failed
	}
	if recorded := s.dependencies.Audit.Record(context.WithoutCancel(ctx), lockAppAction, input.DeviceID, outcome); recorded != nil {
		s.dependencies.Logger.Error("record that the app of a device was locked", "device", input.DeviceID, "error", recorded)
	}
	return nil, err
}

func (s *Service) askForLock(ctx context.Context, caller identity.Caller, device store.Device) error {
	if !caller.IsPerson() || !s.dependencies.IsOwner(caller, device.OwnerLogin) {
		return huma.Error403Forbidden("only the owner of a phone can lock its app")
	}
	isReached, err := s.apps.ReachesApp(ctx, device.ID)
	if err != nil {
		return err
	}
	if !isReached {
		return huma.Error409Conflict(errCannotLock.Error())
	}
	err = s.queries.AskForLock(ctx, store.AskForLockParams{ID: device.ID, AskedAt: new(s.dependencies.Now()), AskedBy: core.CallerName(ctx, s, caller)})
	if err != nil {
		return fmt.Errorf("store that the app of a device has to lock: %w", err)
	}
	s.dependencies.Push.Nudge(device.ID, core.NudgeLock)
	s.publishUpdate(device.ID)
	return nil
}

func (s *Service) putAppLock(ctx context.Context, input *AnswerAppLockInput) (*core.Empty, error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	changed, err := s.queries.AnswerLock(ctx, store.AnswerLockParams{ID: input.DeviceID, AnsweredAt: new(s.dependencies.Now()), IsLocked: input.Body.Locked})
	if err != nil {
		return nil, fmt.Errorf("store that the app of a device is locked: %w", err)
	}
	if changed > 0 {
		s.publishUpdate(input.DeviceID)
	}
	return nil, nil
}

func toAppLock(device store.Device) *AppLock {
	if device.LockAskedAt == nil {
		return nil
	}
	lock := &AppLock{State: lockAsked, AskedAt: *device.LockAskedAt, AskedBy: device.LockAskedBy, AnsweredAt: device.LockAnsweredAt}
	switch {
	case device.LockAnsweredAt == nil:
	case device.AppIsLocked:
		lock.State = lockClosed
	default:
		lock.State = lockOpen
	}
	return lock
}
