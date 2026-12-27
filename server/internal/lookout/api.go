package lookout

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/lookout/store"
)

const (
	tag          = "lookout"
	switchAction = "lookout.switch"
)

type Lookout struct {
	Enabled   bool              `json:"enabled" doc:"Another computer may send messages to the phones of the owner while the hub is away"`
	ChosenID  string            `json:"chosenId,omitempty" doc:"The computer that the owner chose. Absent when the hub finds one by itself"`
	Watcher   *LookoutComputer  `json:"watcher,omitempty" doc:"The one computer that gets access. Absent when there is none"`
	IsWatched bool              `json:"isWatched" doc:"Whether it could tell the phones now"`
	Problem   string            `json:"problem,omitempty" doc:"Why nobody can tell the phones now, for a person to read" translate:"yes"`
	Refusal   string            `json:"refusal,omitempty" doc:"Why the calling device cannot turn this on, for a person to read" translate:"yes"`
	Computers []LookoutComputer `json:"computers" nullable:"false" doc:"The computers that can be chosen"`
}

type LookoutComputer struct {
	DeviceID string `json:"deviceId"`
	Name     string `json:"name"`
}

type ChangeLookoutInput struct {
	Body struct {
		Enabled  bool   `json:"enabled"`
		ChosenID string `json:"chosenId,omitempty" maxLength:"64" doc:"Absent lets the hub find a computer that is always on"`
	}
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("get-lookout", http.MethodGet, "/lookout", tag, "Read which computer watches over the hub", http.StatusOK), s.get)
	huma.Register(api, core.Operation("change-lookout", http.MethodPut, "/lookout", tag, "Let a computer tell the phones when the hub is away. Turning it on or choosing a computer needs a device that may trust computers, usually a phone", http.StatusNoContent), s.change)
}

func (s *Service) get(ctx context.Context, _ *core.Empty) (*core.Output[Lookout], error) {
	row, err := s.queries.GetLookout(ctx)
	if err != nil {
		return nil, fmt.Errorf("read who watches over the hub: %w", err)
	}
	caller, _ := identity.FromContext(ctx)
	refusal, err := s.givers.WhyNotGiver(ctx, caller)
	if err != nil {
		return nil, err
	}
	shown := Lookout{Enabled: row.Enabled, ChosenID: valueOf(row.ChosenID), Refusal: refusal, IsWatched: s.isWatched()}
	devices, err := s.dependencies.Devices.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the computers that can watch over the hub: %w", err)
	}
	shown.Computers = s.choices(devices, shown.ChosenID)
	if watcher := valueOf(row.EntrustedID); watcher != "" {
		shown.Watcher = &LookoutComputer{DeviceID: watcher, Name: nameOf(devices, watcher)}
	}
	if !shown.IsWatched {
		s.mutex.Lock()
		shown.Problem = s.shown.problem
		s.mutex.Unlock()
	}
	return &core.Output[Lookout]{Body: shown}, nil
}

func (s *Service) choices(devices []core.Device, chosenID string) []LookoutComputer {
	linked, hub := s.dependencies.Nodes.NodeIDs(), s.dependencies.Places.HubDevice()
	choices := []LookoutComputer{}
	for _, device := range devices {
		if device.ID != hub && (device.ID == chosenID || slices.Contains(linked, device.ID)) {
			choices = append(choices, LookoutComputer{DeviceID: device.ID, Name: device.DisplayName()})
		}
	}
	slices.SortFunc(choices, func(one, other LookoutComputer) int {
		return cmp.Or(strings.Compare(strings.ToLower(one.Name), strings.ToLower(other.Name)), strings.Compare(one.DeviceID, other.DeviceID))
	})
	return choices
}

func nameOf(devices []core.Device, deviceID string) string {
	index := slices.IndexFunc(devices, func(device core.Device) bool { return device.ID == deviceID })
	if index < 0 {
		return deviceID
	}
	return devices[index].DisplayName()
}

func (s *Service) change(ctx context.Context, input *ChangeLookoutInput) (*core.Empty, error) {
	if err := s.mayChange(ctx, input); err != nil {
		return nil, err
	}
	wanted := store.ChangeLookoutParams{Enabled: input.Body.Enabled}
	if input.Body.ChosenID != "" {
		wanted.ChosenID = &input.Body.ChosenID
	}
	ctx = context.WithoutCancel(ctx)
	if err := s.stopLending(ctx, wanted); err != nil {
		return nil, err
	}
	s.record(ctx, switchAction, target(input), core.Succeeded)
	s.dependencies.Events.Publish(events.SettingsUpdated, nil)
	return nil, nil
}

func target(input *ChangeLookoutInput) string {
	switch {
	case !input.Body.Enabled:
		return "off"
	case input.Body.ChosenID != "":
		return input.Body.ChosenID
	}
	return "automatic"
}

func (s *Service) mayChange(ctx context.Context, input *ChangeLookoutInput) error {
	if !input.Body.Enabled && input.Body.ChosenID == "" {
		return nil
	}
	caller, _ := identity.FromContext(ctx)
	refusal, err := s.givers.WhyNotGiver(ctx, caller)
	if err != nil {
		return err
	}
	if refusal != "" {
		s.record(ctx, switchAction, target(input), core.Refused)
		return huma.Error403Forbidden(refusal)
	}
	chosenID := input.Body.ChosenID
	if chosenID == "" {
		return nil
	}
	if chosenID == s.dependencies.Places.HubDevice() {
		return huma.Error409Conflict("The hub runs on this computer. When the computer is gone, nobody would notice.")
	}
	device, err := s.dependencies.Devices.Find(ctx, chosenID)
	if errors.Is(err, core.ErrNotFound) {
		return huma.Error404NotFound("the computer does not exist")
	}
	if err != nil {
		return fmt.Errorf("find the computer that shall watch over the hub: %w", err)
	}
	if device.BelongsToOther {
		return huma.Error409Conflict("This computer belongs to somebody who may not use the hub.")
	}
	return nil
}

func (s *Service) stopLending(ctx context.Context, wanted store.ChangeLookoutParams) error {
	s.handing.Lock()
	defer s.handing.Unlock()
	before, err := s.queries.GetLookout(ctx)
	if err != nil {
		return fmt.Errorf("read who watches over the hub: %w", err)
	}
	if err := s.queries.ChangeLookout(ctx, wanted); err != nil {
		return fmt.Errorf("store who watches over the hub: %w", err)
	}
	keeps := ""
	if wanted.Enabled {
		keeps = valueOf(wanted.ChosenID)
	}
	s.release(ctx, keeps, valueOf(before.EntrustedID))
	s.restFor(0)
	s.lookSoon()
	return nil
}
