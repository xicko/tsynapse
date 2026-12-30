package devices

import (
	"context"
	"fmt"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	takeAccessAction = "device.access.take"
	giveAccessAction = "device.access.give"
	accessKey        = "access:"
)

type TakenAccess struct {
	At time.Time `json:"at"`
	By string    `json:"by" doc:"The name of the device on which somebody took it away"`
}

type Apps interface {
	Clear(deviceID string)
	ReachesApp(ctx context.Context, deviceID string) (bool, error)
}

type Sites interface {
	CloseSitesOf(ctx context.Context, deviceID string)
}

func (s *Service) UseSites(sites Sites) {
	s.sites = sites
}

func (s *Service) UseApps(apps Apps) {
	s.apps = apps
}

func (s *Service) UseTestPhones(phones core.MarkedPhones) {
	s.testPhones = phones
}

func (s *Service) LoadAccess(ctx context.Context) error {
	taken, err := s.queries.ListDevicesWithoutAccess(ctx)
	if err != nil {
		return fmt.Errorf("read which devices have no access: %w", err)
	}
	for _, deviceID := range taken {
		s.doors.close(deviceID)
	}
	return nil
}

func (s *Service) Enter(ctx context.Context, deviceID string) (visiting context.Context, leave func(), isOpen bool) {
	return s.doors.enter(ctx, deviceID)
}

func (s *Service) deleteAccess(ctx context.Context, input *PathInput) (*core.Empty, error) {
	return nil, s.changeAccess(ctx, input.DeviceID, takeAccessAction)
}

func (s *Service) putAccess(ctx context.Context, input *PathInput) (*core.Empty, error) {
	return nil, s.changeAccess(ctx, input.DeviceID, giveAccessAction)
}

func (s *Service) changeAccess(ctx context.Context, deviceID, action string) error {
	s.doors.changing.Lock()
	defer s.doors.changing.Unlock()
	caller, _ := identity.FromContext(ctx)
	row, err := s.find(ctx, deviceID)
	if err != nil {
		return toProblem(err)
	}
	refusal, err := s.whyNotAccess(ctx, caller, row.Device)
	if err != nil {
		return err
	}
	ctx = context.WithoutCancel(ctx)
	if refusal != nil {
		s.recordAccess(ctx, action, deviceID, core.Refused)
		return refusal
	}
	isTaken := action == takeAccessAction
	if isTaken == s.doors.isClosed(deviceID) {
		return nil
	}
	by := core.CallerName(ctx, s, caller)
	change := store.SetAccessParams{ID: deviceID}
	if isTaken {
		change.TakenAt, change.TakenBy = new(s.dependencies.Now()), by
	}
	if err := s.queries.SetAccess(ctx, change); err != nil {
		s.recordAccess(ctx, action, deviceID, core.Failed)
		return fmt.Errorf("change the access of a device: %w", err)
	}
	said := wording.Say("It can use the hub again, allowed by %s", by)
	if isTaken {
		s.doors.close(deviceID)
		s.apps.Clear(deviceID)
		s.sites.CloseSitesOf(ctx, deviceID)
		said = wording.Say("It cannot use the hub any more. %s took its access away", by)
	} else {
		s.doors.open(deviceID)
	}
	s.recordAccess(ctx, action, deviceID, core.Succeeded)
	s.publishUpdate(deviceID)
	s.tellAccess(ctx, row, caller, said)
	return nil
}

func (s *Service) whyNotAccess(ctx context.Context, caller identity.Caller, device store.Device) (refusal, err error) {
	switch {
	case !caller.IsPerson():
		return huma.Error403Forbidden("only a person can change the access of a phone, and this device has no owner"), nil
	case s.doors.isClosed(caller.DeviceID):
		return huma.Error403Forbidden(core.AccessTaken), nil
	case !s.dependencies.IsOwner(caller, device.OwnerLogin):
		return huma.Error403Forbidden("only the owner of a phone can change its access"), nil
	case caller.DeviceID == device.ID:
		return huma.Error409Conflict("no device takes its own access away, because another one has to give it back"), nil
	case !isPhone(device.Os):
		return huma.Error409Conflict("only a phone or tablet can lose its access. Computers keep it, so that one of them can give it back"), nil
	}
	isForTests, err := s.testPhones.IsTestPhone(ctx, caller.DeviceID)
	if err != nil {
		return nil, err
	}
	if isForTests {
		return huma.Error403Forbidden("this phone is for tests by agents, so an agent could do this in your place. Use another device"), nil
	}
	return nil, nil
}

func (s *Service) recordAccess(ctx context.Context, action, deviceID string, outcome core.Outcome) {
	if err := s.dependencies.Audit.Record(ctx, action, deviceID, outcome); err != nil {
		s.dependencies.Logger.Error("record the access of a device", "action", action, "device", deviceID, "error", err)
	}
}

func (s *Service) tellAccess(ctx context.Context, row store.GetDeviceRow, caller identity.Caller, said wording.Text) {
	err := s.dependencies.Push.Send(ctx, core.Message{
		Title:           wording.AsIs(toCoreDevice(row).DisplayName()),
		Body:            said,
		Category:        core.CategoryDevices,
		Key:             accessKey + row.Device.ID,
		Data:            map[string]string{"deviceId": row.Device.ID},
		ExcludeDeviceID: caller.DeviceID,
		Urgent:          true,
		OnlyPushed:      true,
	})
	if err != nil {
		s.dependencies.Logger.Warn("tell the other devices about the access of one", "device", row.Device.ID, "error", err)
	}
}

func toTakenAccess(device store.Device) *TakenAccess {
	if device.AccessTakenAt == nil {
		return nil
	}
	return &TakenAccess{At: *device.AccessTakenAt, By: device.AccessTakenBy}
}
