package devices

import (
	"context"
	"fmt"
	"slices"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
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

	ReceivesFiles bool `json:"receivesFiles,omitempty" doc:"The app on it fetches the files that are for it by itself, so it can be the recipient of an upload"`

	ReceivesCopies bool `json:"receivesCopies,omitempty" doc:"The app on it puts what is copied on the other devices of its owner into its clipboard, and wants to be told about it"`

	ReceivesChats bool `json:"receivesChats,omitempty" doc:"The app on it knows chats with one device: it shows a message that is for it alone, and opens the right chat"`

	FetchesStraight bool `json:"fetchesStraight,omitempty" doc:"The app on it can fetch a file that is for it straight from the device that offers it, not only from the hub"`
}

type ReportFactsInput struct {
	PathInput
	Body DeviceFacts
}

func (s *Service) ReportMachine(ctx context.Context, deviceID string, machine nodelink.Machine, appVersion string) error {
	return s.storeFacts(ctx, deviceID, machine, appVersion, takes{})
}

type takes struct {
	files    bool
	copies   bool
	chats    bool
	straight bool
}

func (s *Service) storeFacts(ctx context.Context, deviceID string, machine nodelink.Machine, appVersion string, app takes) error {
	kind := machine.Kind
	if !slices.Contains(knownKinds, kind) {
		kind = nodelink.KindUnknown
	}
	stored, err := s.queries.StoreFacts(ctx, store.StoreFactsParams{
		DeviceID:   deviceID,
		Kind:       string(kind),
		Model:      shorten.Printable(machine.Model, longestName),
		System:     shorten.Printable(machine.System, longestName),
		ChosenName: shorten.Printable(machine.ChosenName, longestName),
		AppVersion: shorten.Printable(appVersion, longestName),
		ReportedAt: s.dependencies.Now(),

		ReceivesFiles:   app.files,
		ReceivesCopies:  app.copies,
		ReceivesChats:   app.chats,
		FetchesStraight: app.straight,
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
	return &core.Empty{}, s.storeFacts(ctx, input.DeviceID, machine, input.Body.AppVersion, takes{
		files:    input.Body.ReceivesFiles,
		copies:   input.Body.ReceivesCopies,
		chats:    input.Body.ReceivesChats,
		straight: input.Body.FetchesStraight,
	})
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

		ReceivesFiles:   row.ReceivesFiles,
		ReceivesCopies:  row.ReceivesCopies,
		ReceivesChats:   row.ReceivesChats,
		FetchesStraight: row.FetchesStraight,
	}
}
