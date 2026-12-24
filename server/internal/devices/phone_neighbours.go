package devices

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"tailscale.com/client/local"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const mostSoughtComputers = 16

type SoughtComputer struct {
	DeviceID  string   `json:"deviceId"`
	Address   string   `json:"address" doc:"Its address on the tailnet"`
	Endpoints []string `json:"endpoints" nullable:"false" doc:"Where it told Tailscale it is on its own network, with the port of Tailscale. The phone may only believe a card at one of them while Tailscale reaches the computer there"`
}

type SoughtComputerList struct {
	Items []SoughtComputer `json:"items" nullable:"false"`
}

type FoundCard struct {
	DeviceID   string `json:"deviceId" minLength:"1" maxLength:"100"`
	MACAddress string `json:"macAddress" maxLength:"17"`
	Address    string `json:"address" maxLength:"18" doc:"Where it was found, with the size of the network, like 192.0.2.40/24"`
	Router     string `json:"router,omitempty" maxLength:"17" doc:"The hardware address of the router of that network"`
}

type ReportNeighboursInput struct {
	PathInput
	Body struct {
		Items []FoundCard `json:"items" nullable:"false" maxItems:"16"`
	}
}

func (s *Service) getNeighbours(ctx context.Context, input *PathInput) (*core.Output[SoughtComputerList], error) {
	if err := s.requirePhone(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	sought, _, err := s.soughtComputers(ctx)
	if err != nil {
		return nil, err
	}
	return &core.Output[SoughtComputerList]{Body: SoughtComputerList{Items: sought}}, nil
}

func (s *Service) putNeighbours(ctx context.Context, input *ReportNeighboursInput) (*core.Empty, error) {
	if err := s.requirePhone(ctx, input.DeviceID); err != nil {
		return nil, err
	}
	sought, cards, err := s.soughtComputers(ctx)
	if err != nil {
		return nil, err
	}
	for _, found := range input.Body.Items {
		card, usable := cardFoundByPhone(found, sought)
		if !usable || belongsToAnother(card, cards, found.DeviceID) {
			continue
		}
		if err := s.keepCards(ctx, found.DeviceID, []store.DeviceCard{card}); err != nil {
			return nil, toProblem(err)
		}
		card.DeviceID = found.DeviceID
		cards = append(cards, card)
	}
	return &core.Empty{}, nil
}

func (s *Service) requirePhone(ctx context.Context, deviceID string) error {
	caller, err := core.RequireSelf(ctx, deviceID)
	if err != nil {
		return err
	}
	row, err := s.find(ctx, deviceID)
	if err != nil {
		return toProblem(err)
	}
	if len(caller.Tags) > 0 || !strings.EqualFold(row.Device.Os, "android") {
		return huma.Error403Forbidden("only an Android phone with a login may look for the network cards of computers")
	}
	return nil
}

func (s *Service) soughtComputers(ctx context.Context) ([]SoughtComputer, []store.DeviceCard, error) {
	devices, err := s.queries.ListDevices(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("list devices: %w", err)
	}
	cards, err := s.queries.ListCards(ctx, "")
	if err != nil {
		return nil, nil, fmt.Errorf("list the network cards: %w", err)
	}
	sought := []SoughtComputer{}
	for _, row := range devices {
		address := mainAddress(row.Device.Addresses)
		if len(sought) == mostSoughtComputers || !address.Is4() || !needsNeighbour(row, cards, s.dependencies.Now()) {
			continue
		}
		endpoints, err := s.localEndpoints(ctx, address)
		if err != nil {
			return nil, nil, err
		}
		if len(endpoints) > 0 {
			sought = append(sought, SoughtComputer{DeviceID: row.Device.ID, Address: address.String(), Endpoints: endpoints})
		}
	}
	return sought, cards, nil
}

func (s *Service) localEndpoints(ctx context.Context, address netip.Addr) ([]string, error) {
	who, err := s.dependencies.Tailnet.WhoIs(ctx, address.String())
	if errors.Is(err, local.ErrPeerNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ask tailscale where a computer is: %w", err)
	}
	var found []string
	for _, endpoint := range who.Node.Endpoints {
		if endpoint.Addr().Is4() && endpoint.Addr().IsPrivate() {
			found = append(found, endpoint.String())
		}
	}
	return found, nil
}

func cardFoundByPhone(found FoundCard, sought []SoughtComputer) (store.DeviceCard, bool) {
	address, err := netip.ParsePrefix(found.Address)
	if err != nil {
		return store.DeviceCard{}, false
	}
	wasSought := slices.ContainsFunc(sought, func(computer SoughtComputer) bool {
		return computer.DeviceID == found.DeviceID && slices.ContainsFunc(computer.Endpoints, func(endpoint string) bool {
			return strings.HasPrefix(endpoint, address.Addr().String()+":")
		})
	})
	if !wasSought {
		return store.DeviceCard{}, false
	}
	card := nodelink.WakeCard{MACAddress: found.MACAddress, Medium: nodelink.MediumUnknown, Address: address, Router: found.Router}
	usable := usableCards([]nodelink.WakeCard{card}, foundByNeighbour)
	if len(usable) == 0 {
		return store.DeviceCard{}, false
	}
	return usable[0], true
}
