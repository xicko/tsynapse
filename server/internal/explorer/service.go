package explorer

import (
	"context"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type Service struct {
	dependencies core.Dependencies
	tickets      *tickets
}

func New(dependencies core.Dependencies) *Service {
	return &Service{dependencies: dependencies, tickets: newTickets()}
}

func (s *Service) Run(context.Context) error { return nil }

func admit(ctx context.Context) error {
	caller, found := identity.FromContext(ctx)
	if !found {
		return huma.Error401Unauthorized("the caller is unknown")
	}
	if caller.Login == "" {
		return huma.Error403Forbidden("the files of a device belong to a person, and this device has no login")
	}
	return nil
}

func (s *Service) ask(ctx context.Context, deviceID, method string, parameters, result any) error {
	return s.askFor(ctx, patience, deviceID, method, parameters, result)
}

func (s *Service) askFor(ctx context.Context, wait time.Duration, deviceID, method string, parameters, result any) error {
	if err := admit(ctx); err != nil {
		return err
	}
	return problemOf(s.call(ctx, wait, deviceID, method, parameters, result))
}

func (s *Service) call(ctx context.Context, wait time.Duration, deviceID, method string, parameters, result any) error {
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	err := s.dependencies.Nodes.Call(ctx, deviceID, method, parameters, result)
	if nodelink.HasCode(err, nodelink.CodeUnavailable) && !slices.Contains(s.dependencies.Nodes.WithCapability(nodelink.CapabilityExplorer), deviceID) {
		name := core.NameOf(context.WithoutCancel(ctx), s.dependencies.Devices, deviceID)
		return nodelink.Errorf(nodelink.CodeUnavailable, "the hub cannot show the files of %s. Update tsynapse there, turn on “Show all files” there, and allow it under Devices", name)
	}
	return err
}

func (s *Service) change(ctx context.Context, deviceID, action, method string, parameters, result any) error {
	if err := admit(ctx); err != nil {
		s.note(ctx, action, deviceID, core.Refused)
		return err
	}
	err := s.call(ctx, patience, deviceID, method, parameters, result)
	outcome := core.OutcomeOf(err)
	if nodelink.HasCode(err, nodelink.CodeExplorerUnreachable) && method != nodelink.MethodExplorerKeepServer {
		outcome = core.Unanswered
	}
	s.note(ctx, action, deviceID, outcome)
	return problemOf(err)
}

func (s *Service) note(ctx context.Context, action, deviceID string, outcome core.Outcome) {
	if err := s.dependencies.Audit.Record(context.WithoutCancel(ctx), action, deviceID, outcome); err != nil {
		s.dependencies.Logger.Error("record a change of files", "device", deviceID, "action", action, "error", err)
	}
}

func (i SpotInput) spot() (nodelink.ExplorerSpot, error) {
	return spotOf(i.PlaceID, i.Path, "query.path")
}

func (s ExplorerSpot) forNode(location string) (nodelink.ExplorerSpot, error) {
	return spotOf(s.PlaceID, s.Path, location)
}

func spotOf(placeID, path, location string) (nodelink.ExplorerSpot, error) {
	if !nodelink.IsExplorerPath(path) {
		return nodelink.ExplorerSpot{}, badName(location, "expected names with single slashes between them, without . and ..")
	}
	return nodelink.ExplorerSpot{PlaceID: placeID, Path: path}, nil
}

func (s *Service) places(ctx context.Context, input *HostInput) (*core.Output[ExplorerPlaceList], error) {
	var answer nodelink.ExplorerPlaces
	if err := s.ask(ctx, input.DeviceID, nodelink.MethodExplorerPlaces, nil, &answer); err != nil {
		return nil, err
	}
	list := ExplorerPlaceList{Items: make([]ExplorerPlace, 0, len(answer.Items))}
	for _, one := range answer.Items {
		list.Items = append(list.Items, placeOf(one))
	}
	return &core.Output[ExplorerPlaceList]{Body: list}, nil
}

func placeOf(told nodelink.ExplorerPlace) ExplorerPlace {
	place := ExplorerPlace{
		ID: told.ID, Kind: told.Kind, Name: told.Name, Folder: told.Folder, Server: told.Server, State: told.State, Reason: told.Reason,
		Can: told.Can, FreeBytes: told.FreeBytes, TotalBytes: told.TotalBytes, Address: (*ExplorerServerAddress)(told.Address),
	}
	if place.Can == nil {
		place.Can = []string{}
	}
	return place
}

func (s *Service) entries(ctx context.Context, input *EntriesInput) (*core.Output[ExplorerFolder], error) {
	spot, err := input.spot()
	if err != nil {
		return nil, err
	}
	var answer nodelink.ExplorerFolder
	if err := s.ask(ctx, input.DeviceID, nodelink.MethodExplorerList, nodelink.ExplorerList{
		ExplorerSpot: spot, Sort: input.Sort, Descending: input.Descending, Hidden: input.Hidden, Search: input.Search, Limit: input.Limit, Cursor: input.Cursor,
	}, &answer); err != nil {
		return nil, err
	}
	page := ExplorerFolder{Items: make([]ExplorerEntry, 0, len(answer.Items)), Total: answer.Total, NextCursor: answer.NextCursor, Mark: answer.Mark, CanWrite: answer.CanWrite, Archive: answer.Archive, NotShown: (*ExplorerNotShown)(answer.NotShown)}
	for _, one := range answer.Items {
		page.Items = append(page.Items, ExplorerEntry(one))
	}
	return &core.Output[ExplorerFolder]{Body: page}, nil
}

func (s *Service) entry(ctx context.Context, input *SpotInput) (*core.Output[ExplorerDetails], error) {
	spot, err := input.spot()
	if err != nil {
		return nil, err
	}
	var answer nodelink.ExplorerDetails
	if err := s.ask(ctx, input.DeviceID, nodelink.MethodExplorerLook, spot, &answer); err != nil {
		return nil, err
	}
	needsPhone, err := s.staysClosed(ctx, input.DeviceID, answer.IsPrivate)
	if err != nil {
		return nil, err
	}
	details := ExplorerDetails{ExplorerEntry: ExplorerEntry(answer.ExplorerEntry), Folder: answer.Folder, Target: answer.Target, NeedsPhone: needsPhone, CreatedAt: answer.CreatedAt}
	return &core.Output[ExplorerDetails]{Body: details}, nil
}

func (s *Service) makeFolder(ctx context.Context, input *ExplorerNamedInput) (*core.Output[ExplorerEntry], error) {
	return s.name(ctx, nodelink.MethodExplorerMakeFolder, input)
}

func (s *Service) rename(ctx context.Context, input *ExplorerNamedInput) (*core.Output[ExplorerEntry], error) {
	if input.Body.At.Path == "" {
		return nil, badName("body.at.path", "expected a file or a folder, not the place itself")
	}
	return s.name(ctx, nodelink.MethodExplorerRename, input)
}

func (s *Service) expect(ctx context.Context, input *ExplorerExpectedInput) (*core.Empty, error) {
	spot, err := input.Body.To.forNode("body.to.path")
	if err != nil {
		return nil, err
	}
	deviceID := input.Body.To.DeviceID
	if err := s.needPhoneToChange(ctx, deviceID, spot.PlaceID); err != nil {
		return nil, err
	}
	caller, _ := identity.FromContext(ctx)
	return nil, s.change(ctx, deviceID, nodelink.MethodExplorerExpect, nodelink.MethodExplorerExpect, nodelink.ExplorerExpected{SenderID: caller.DeviceID, Keys: input.Body.Keys, To: spot}, nil)
}

func (s *Service) name(ctx context.Context, method string, input *ExplorerNamedInput) (*core.Output[ExplorerEntry], error) {
	spot, err := input.Body.At.forNode("body.at.path")
	if err != nil {
		return nil, err
	}
	if !nodelink.IsExplorerName(input.Body.Name) {
		return nil, badName("body.name", "expected a name without a slash")
	}
	if err := s.needPhoneToChange(ctx, input.Body.At.DeviceID, spot.PlaceID); err != nil {
		return nil, err
	}
	var made nodelink.ExplorerEntry
	if err := s.change(ctx, input.Body.At.DeviceID, method, method, nodelink.ExplorerNamed{ExplorerSpot: spot, Name: input.Body.Name}, &made); err != nil {
		return nil, err
	}
	return &core.Output[ExplorerEntry]{Body: ExplorerEntry(made)}, nil
}
