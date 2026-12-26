package packages

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	setUpAction  = "packages.set_up"
	forgetAction = "packages.forget"
	noManager    = "packages:no-manager"
)

func (s *Service) listComputers(ctx context.Context, _ *core.Empty) (*core.Output[RememberedComputers], error) {
	if err := onlyForAPerson(ctx); err != nil {
		return nil, err
	}
	rows, err := s.queries.ListComputers(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the computers with programs: %w", err)
	}
	devices, err := s.devices.List(ctx)
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	for _, device := range devices {
		names[device.ID] = device.DisplayName()
	}
	remembered := RememberedComputers{Items: []RememberedComputer{}}
	for _, row := range rows {
		var lists []PackageList
		if err := json.Unmarshal(row.Lists, &lists); err != nil {
			return nil, fmt.Errorf("decode the programs of a computer: %w", err)
		}
		computer := RememberedComputer{DeviceID: row.NodeID, Name: names[row.NodeID], OS: row.Os, ReadAt: row.ReadAt}
		if _, isThere := names[row.NodeID]; !isThere {
			computer.Gone, computer.Name = true, core.ShortName(row.Name)
		}
		for _, list := range lists {
			if list.Manager != string(nodelink.ManagerNone) {
				computer.Programs += len(list.Packages)
			}
		}
		remembered.Items = append(remembered.Items, computer)
	}
	return &core.Output[RememberedComputers]{Body: remembered}, nil
}

func (s *Service) forget(ctx context.Context, input *DeviceInput) (*core.Empty, error) {
	if err := onlyForAPerson(ctx); err != nil {
		return nil, err
	}
	forgotten, err := s.queries.ForgetLists(ctx, input.DeviceID)
	if err != nil {
		return nil, fmt.Errorf("forget the programs of a computer: %w", err)
	}
	if forgotten == 0 {
		return nil, huma.Error404NotFound("the hub remembers no programs of this device")
	}
	s.record(ctx, forgetAction, input.DeviceID, nil)
	return nil, nil
}

func (s *Service) writeFile(ctx context.Context, input *FileInput) (*core.Output[PackageFile], error) {
	if err := onlyForAPerson(ctx); err != nil {
		return nil, err
	}
	chosen, err := chosenLists(input.Body.Lists)
	if err != nil {
		return nil, err
	}
	var written nodelink.PackageCommand
	err = s.nodes.Call(ctx, input.DeviceID, nodelink.MethodPackageFile, chosen, &written)
	s.record(ctx, setUpAction, input.DeviceID, err)
	var refused *nodelink.Error
	switch {
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return nil, errOlderNode
	case nodelink.HasCode(err, nodelink.CodeNotFound) && errors.As(err, &refused):
		return nil, core.Problem(http.StatusConflict, noManager, refused.Message)
	case err != nil:
		return nil, core.NodeError(err)
	}
	return &core.Output[PackageFile]{Body: PackageFile{Command: written.Command}}, nil
}

func chosenLists(lists []ChosenList) (nodelink.PackageLists, error) {
	chosen := nodelink.PackageLists{}
	for _, list := range lists {
		manager := nodelink.PackageManager(list.Manager)
		named := nodelink.PackageList{Manager: manager, Packages: []nodelink.Package{}}
		for place, wanted := range list.Packages {
			entry := nodelink.Package{Name: wanted.Name, Kind: nodelink.PackageKind(wanted.Kind), Number: wanted.Number}
			if !entry.IsOnlyAName(manager) || manager == nodelink.ManagerAppStore && entry.Number == "" {
				return chosen, huma.Error422UnprocessableEntity(fmt.Sprintf("program %d of %s is not one that can be installed from a list", place+1, list.Manager))
			}
			named.Packages = append(named.Packages, entry)
		}
		chosen.Lists = append(chosen.Lists, named)
	}
	return chosen, nil
}

func (s *Service) record(ctx context.Context, action, deviceID string, problem error) {
	outcome := core.Succeeded
	if problem != nil {
		outcome = core.Failed
	}
	if err := s.audit.Record(context.WithoutCancel(ctx), action, deviceID, outcome); err != nil {
		s.logger.Error("record what happened to a list of programs", "action", action, "device", deviceID, "error", err)
	}
}
