package testphones

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/testphones/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	longestUnused = 10 * time.Minute
	restFor       = 10 * time.Minute
	tidyInterval  = 15 * time.Second

	phoneSystem = "android"
)

type pace struct {
	afterTouch time.Duration
	afterOpen  time.Duration
	lookAgain  time.Duration
}

var defaultPace = pace{afterTouch: 600 * time.Millisecond, afterOpen: 2500 * time.Millisecond, lookAgain: 5 * time.Second}

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	hands        core.PhoneHands
	users        core.PhoneUsers
	givers       core.Givers
	grips        *grips
	bell         *bell
	ended        func(ctx context.Context, sessionID uuid.UUID, deviceID string)
	pace         pace
}

func New(dependencies core.Dependencies, hands core.PhoneHands, users core.PhoneUsers) *Service {
	return &Service{
		dependencies: dependencies,
		queries:      store.New(dependencies.Database),
		hands:        hands,
		users:        users,
		grips:        newGrips(),
		bell:         newBell(),
		pace:         defaultPace,
	}
}

func (s *Service) UseGivers(givers core.Givers) {
	s.givers = givers
}

func (s *Service) TellEnded(note func(ctx context.Context, sessionID uuid.UUID, deviceID string)) {
	s.ended = note
}

func (s *Service) Holds(ctx context.Context, sessionID uuid.UUID, deviceID string) (bool, error) {
	use, err := s.queries.FindUseOfSession(ctx, sessionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("find the phone of a session: %w", err)
	}
	return use.DeviceID == deviceID && !use.IsSimulated, nil
}

func (s *Service) Run(ctx context.Context) error {
	ticker := time.NewTicker(tidyInterval)
	defer ticker.Stop()
	for {
		if err := s.tidy(ctx); err != nil && !errors.Is(err, context.Canceled) {
			s.dependencies.Logger.Error("end what agents left of the phones", "error", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func (s *Service) AreAny(ctx context.Context) (bool, error) {
	are, err := s.queries.IsAnyTestPhone(ctx)
	if err != nil {
		return false, fmt.Errorf("look for a phone for tests: %w", err)
	}
	return are, nil
}

func (s *Service) IsTestPhone(ctx context.Context, deviceID string) (bool, error) {
	_, err := s.queries.FindTestPhone(ctx, deviceID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return false, fmt.Errorf("find out if a phone is for tests: %w", err)
	}
	return err == nil, nil
}

func (s *Service) list(ctx context.Context, _ *struct{}) (*core.Output[TestPhoneList], error) {
	rows, err := s.queries.ListTestPhones(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the phones for tests: %w", err)
	}
	uses, simulated, err := s.openUses(ctx)
	if err != nil {
		return nil, err
	}
	caller, _ := identity.FromContext(ctx)
	refusal, err := s.givers.WhyNotGiver(ctx, caller)
	if err != nil {
		return nil, err
	}
	list := TestPhoneList{Items: make([]TestPhone, 0, len(rows)), Refusal: refusal}
	for _, row := range rows {
		item := TestPhone{DeviceID: row.DeviceID, AllowedAt: row.AllowedAt, AllowedBy: row.AllowedByName}
		if row.RestsUntil != nil && row.RestsUntil.After(s.dependencies.Now()) {
			item.RestsUntil = row.RestsUntil
		}
		if use, isUsed := uses[row.DeviceID]; isUsed {
			if item.Use, err = s.shownUse(ctx, use); err != nil {
				return nil, err
			}
		}
		list.Items = append(list.Items, item)
	}
	for _, use := range simulated {
		shown, err := s.shownUse(ctx, use)
		if err != nil {
			return nil, err
		}
		if shown != nil {
			list.Simulated = append(list.Simulated, *shown)
		}
	}
	return &core.Output[TestPhoneList]{Body: list}, nil
}

func (s *Service) shownUse(ctx context.Context, use store.TestPhoneUse) (*PhoneUse, error) {
	user, err := s.users.PhoneUser(ctx, use.SessionID)
	if errors.Is(err, core.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &PhoneUse{SessionID: use.SessionID.String(), NodeID: user.NodeID, Title: user.Title, Since: use.BeganAt, UsedAt: use.UsedAt}, nil
}

func (s *Service) openUses(ctx context.Context) (real map[string]store.TestPhoneUse, simulated []store.TestPhoneUse, err error) {
	rows, err := s.queries.ListOpenUses(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("list who uses a phone for tests: %w", err)
	}
	real = make(map[string]store.TestPhoneUse, len(rows))
	for _, use := range rows {
		if use.IsSimulated {
			simulated = append(simulated, use)
		} else {
			real[use.DeviceID] = use
		}
	}
	return real, simulated, nil
}

func (s *Service) allow(ctx context.Context, input *PathInput) (*core.Empty, error) {
	caller, _ := identity.FromContext(ctx)
	refusal, err := s.givers.WhyNotGiver(ctx, caller)
	if err != nil {
		return nil, err
	}
	if refusal != "" {
		return nil, s.refuse(ctx, input.DeviceID, huma.Error403Forbidden(refusal))
	}
	device, err := s.dependencies.Devices.Find(ctx, input.DeviceID)
	if errors.Is(err, core.ErrNotFound) {
		return nil, huma.Error404NotFound("the device does not exist")
	}
	if err != nil {
		return nil, fmt.Errorf("find a phone for tests: %w", err)
	}
	if !strings.EqualFold(device.OS, phoneSystem) {
		return nil, s.refuse(ctx, input.DeviceID, huma.Error409Conflict("agents can use only an Android phone or tablet"))
	}
	by := core.CallerName(ctx, s.dependencies.Devices, caller)
	added, err := s.queries.AllowTestPhone(ctx, store.AllowTestPhoneParams{DeviceID: device.ID, AllowedAt: s.dependencies.Now(), AllowedByLogin: caller.Login, AllowedByName: by})
	if err != nil {
		return nil, fmt.Errorf("let agents use a phone: %w", err)
	}
	if added == 0 {
		woken, err := s.queries.SetRest(ctx, store.SetRestParams{DeviceID: device.ID})
		if err != nil {
			return nil, fmt.Errorf("end the rest of a phone: %w", err)
		}
		if woken > 0 {
			s.changed()
		}
		return nil, nil
	}
	s.record(ctx, "allow", device.ID, core.Succeeded)
	s.changed()
	s.users.PhonesChanged()
	err = s.dependencies.Push.Send(ctx, core.Message{
		Title:           wording.AsIs(device.DisplayName()),
		Body:            wording.Say("Agents may use this phone for tests now, allowed by %s", by),
		Category:        core.CategoryComputers,
		Key:             "test-phone:" + device.ID,
		Data:            map[string]string{"deviceId": device.ID},
		ExcludeDeviceID: caller.DeviceID,
		Urgent:          true,
		OnlyPushed:      true,
	})
	if err != nil {
		s.dependencies.Logger.Warn("tell the other devices about a phone for tests", "error", err)
	}
	return nil, nil
}

func (s *Service) refuse(ctx context.Context, deviceID string, reason error) error {
	s.record(ctx, "allow", deviceID, core.Refused)
	return reason
}

func (s *Service) forbid(ctx context.Context, input *PathInput) (*core.Empty, error) {
	use, isUsed, err := s.useOfPhone(ctx, input.DeviceID)
	if err != nil {
		return nil, err
	}
	removed, err := s.queries.ForbidTestPhone(ctx, input.DeviceID)
	if err != nil {
		return nil, fmt.Errorf("take a phone from the agents: %w", err)
	}
	if isUsed {
		s.grips.loosen(use.ID)
		s.tellEnded(use)
	}
	if removed > 0 {
		s.record(ctx, "forbid", input.DeviceID, core.Succeeded)
		s.changed()
		s.users.PhonesChanged()
	}
	return nil, nil
}

func (s *Service) takeBack(ctx context.Context, input *PathInput) (*core.Empty, error) {
	use, isUsed, err := s.useOfPhone(ctx, input.DeviceID)
	if err != nil || !isUsed {
		return nil, err
	}
	ctx = context.WithoutCancel(ctx)
	if _, err := s.queries.SetRest(ctx, store.SetRestParams{DeviceID: input.DeviceID, RestsUntil: new(s.dependencies.Now().Add(restFor))}); err != nil {
		return nil, fmt.Errorf("let a phone rest: %w", err)
	}
	err = s.end(ctx, use, endedByOwner)
	s.record(ctx, "take_back", input.DeviceID, outcomeOf(err))
	return nil, err
}

func (s *Service) stopSimulated(ctx context.Context, input *SimulatedInput) (*core.Empty, error) {
	use, err := s.queries.FindUseOfSession(ctx, input.SessionID)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && !use.IsSimulated {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find the simulated phone of a session: %w", err)
	}
	err = s.end(context.WithoutCancel(ctx), use, endedByOwner)
	s.recordUse(ctx, "take_back", use, outcomeOf(err))
	return nil, err
}

func (s *Service) useOfPhone(ctx context.Context, deviceID string) (use store.TestPhoneUse, isUsed bool, err error) {
	use, err = s.queries.FindUseOfPhone(ctx, deviceID)
	if errors.Is(err, pgx.ErrNoRows) {
		return use, false, nil
	}
	if err != nil {
		return use, false, fmt.Errorf("find who uses a phone: %w", err)
	}
	return use, true, nil
}

func (s *Service) changed() {
	s.bell.ring()
	s.dependencies.Events.Publish(events.TestPhonesUpdated, nil)
}

func (s *Service) record(ctx context.Context, action, deviceID string, outcome core.Outcome) {
	if err := s.dependencies.Audit.Record(context.WithoutCancel(ctx), "test_phone."+action, deviceID, outcome); err != nil {
		s.dependencies.Logger.Error("record the use of a phone", "action", action, "device", deviceID, "error", err)
	}
}

func (s *Service) recordUse(ctx context.Context, action string, use store.TestPhoneUse, outcome core.Outcome) {
	target := use.DeviceID
	if use.IsSimulated {
		target = nodelink.SimulatedPhone + "@" + use.DeviceID
	}
	s.record(ctx, action, target, outcome)
}

func outcomeOf(err error) core.Outcome {
	var refused core.AgentRefusalError
	switch {
	case err == nil:
		return core.Succeeded
	case errors.As(err, &refused):
		return core.Refused
	default:
		return core.Failed
	}
}
