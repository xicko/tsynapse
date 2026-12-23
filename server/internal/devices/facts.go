package devices

import (
	"context"
	"fmt"
	"slices"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var knownKinds = []nodelink.MachineKind{
	nodelink.KindPhone, nodelink.KindTablet, nodelink.KindLaptop, nodelink.KindDesktop, nodelink.KindServer,
}

type DeviceFacts struct {
	Kind       string `json:"kind" enum:"phone,tablet,laptop,desktop,server,unknown"`
	Model      string `json:"model,omitempty" maxLength:"100" doc:"What the maker calls it"`
	System     string `json:"system,omitempty" maxLength:"100" doc:"The system with its version, like Android 16"`
	ChosenName string `json:"chosenName,omitempty" maxLength:"100" doc:"The name in the settings of the device"`
	AppVersion string `json:"appVersion,omitempty" maxLength:"100" doc:"The version of tsynapse on it"`
}

type ReportFactsInput struct {
	PathInput
	Body DeviceFacts
}

func (s *Service) ReportMachine(ctx context.Context, deviceID string, machine nodelink.Machine, appVersion string) error {
	kind := machine.Kind
	if !slices.Contains(knownKinds, kind) {
		kind = nodelink.KindUnknown
	}
	stored, err := s.queries.StoreFacts(ctx, store.StoreFactsParams{
		DeviceID:   deviceID,
		Kind:       string(kind),
		Model:      plainName(machine.Model),
		System:     plainName(machine.System),
		ChosenName: plainName(machine.ChosenName),
		AppVersion: plainName(appVersion),
		ReportedAt: s.dependencies.Now(),
	})
	if err != nil {
		return fmt.Errorf("store what a device is: %w", err)
	}
	if stored > 0 {
		s.publishUpdate(deviceID)
	}
	return nil
}

func (s *Service) putFacts(ctx context.Context, input *ReportFactsInput) (*core.Empty, error) {
	if _, err := core.RequireSelf(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	machine := nodelink.Machine{
		Kind:       nodelink.MachineKind(input.Body.Kind),
		Model:      input.Body.Model,
		System:     input.Body.System,
		ChosenName: input.Body.ChosenName,
	}
	return &core.Empty{}, s.ReportMachine(ctx, input.DeviceID, machine, input.Body.AppVersion)
}

func toFacts(row store.GetDeviceRow) *DeviceFacts {
	if row.FactKind == nil || row.FactModel == nil || row.FactSystem == nil || row.FactChosenName == nil || row.FactAppVersion == nil {
		return nil
	}
	return &DeviceFacts{
		Kind:       *row.FactKind,
		Model:      *row.FactModel,
		System:     *row.FactSystem,
		ChosenName: *row.FactChosenName,
		AppVersion: *row.FactAppVersion,
	}
}
