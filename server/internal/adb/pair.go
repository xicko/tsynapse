package adb

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const pairTimeout = 12 * time.Second

var errNobodyPairs = errors.New("nobody answers on the pairing port")

func (s *Service) listPairing(ctx context.Context, input *PathInput) (*core.Output[ADBPairingComputerList], error) {
	device, err := s.findToPair(ctx, input.DeviceID)
	if err != nil {
		return nil, err
	}
	known, unknown := s.orderFor(ctx, device.ID).allowedFirst(s.linkedNodes())
	computers := []ADBPairingComputer{}
	for _, nodeID := range slices.Concat(unknown, known) {
		computers = append(computers, ADBPairingComputer{NodeID: nodeID, DisplayName: core.NameOf(ctx, s.dependencies.Devices, nodeID)})
	}
	if len(computers) == 0 {
		return nil, errNoNode()
	}
	return &core.Output[ADBPairingComputerList]{Body: ADBPairingComputerList{Items: computers}}, nil
}

func (s *Service) pair(ctx context.Context, input *PairADBInput) (*core.Output[ADBPairing], error) {
	device, err := s.findToPair(ctx, input.DeviceID)
	if err != nil {
		return nil, err
	}
	if device.ADBPort == int(input.Body.Port) {
		s.record(ctx, "adb.pair", device.ID, core.Refused)
		return nil, core.Problem(http.StatusConflict, otherPort, otherDetail)
	}
	paired, err := s.pairWith(ctx, device, input.Body.NodeID, input.Body.Port, input.Body.Code)
	s.record(ctx, "adb.pair", device.ID, outcomeOf(err))
	if err != nil {
		return nil, err
	}
	s.learn(ctx, device.ID, paired.NodeID, stateReady)
	return &core.Output[ADBPairing]{Body: paired}, nil
}

func (s *Service) findToPair(ctx context.Context, deviceID string) (core.Device, error) {
	device, err := s.dependencies.Devices.Find(ctx, deviceID)
	if errors.Is(err, core.ErrNotFound) {
		return device, huma.Error404NotFound("the device does not exist")
	}
	if err != nil {
		return device, fmt.Errorf("find the device to pair: %w", err)
	}
	if !strings.EqualFold(device.OS, "android") || !device.Address.IsValid() {
		return device, huma.Error409Conflict("only an Android device can be paired")
	}
	return device, nil
}

func (s *Service) pairWith(ctx context.Context, device core.Device, nodeID string, port uint16, code string) (ADBPairing, error) {
	linked := s.linkedNodes()
	if !slices.Contains(linked, nodeID) {
		return ADBPairing{}, errComputerLeft()
	}
	err := s.pairAt(ctx, nodeID, device.Address, port, code)
	if !errors.Is(err, errNobodyPairs) {
		return ADBPairing{NodeID: nodeID}, err
	}
	if !device.PlaceAddress.IsValid() {
		return ADBPairing{}, core.Problem(http.StatusConflict, notPairing, overTailscaleDetail)
	}
	order := s.orderFor(ctx, device.ID)
	if !slices.Contains(order.beside, nodeID) {
		return ADBPairing{}, core.Problem(http.StatusConflict, notPairing, s.withWhoIsBeside(ctx, overTailscaleDetail, order, linked))
	}
	err = s.pairAt(ctx, nodeID, device.PlaceAddress, port, code)
	if errors.Is(err, errNobodyPairs) {
		return ADBPairing{}, core.Problem(http.StatusConflict, notPairing, nowhereDetail)
	}
	return ADBPairing{NodeID: nodeID, InItsNetwork: err == nil}, err
}

func (s *Service) withWhoIsBeside(ctx context.Context, detail string, order nodeOrder, linked []string) string {
	for _, nodeID := range order.sorted(linked) {
		if slices.Contains(order.beside, nodeID) {
			return fmt.Sprintf(besideDetail, detail, core.NameOf(ctx, s.dependencies.Devices, nodeID))
		}
	}
	return detail
}

func (s *Service) pairAt(ctx context.Context, nodeID string, address netip.Addr, port uint16, code string) error {
	ctx, cancel := context.WithTimeout(ctx, pairTimeout)
	defer cancel()
	var answer nodelink.ADBPaired
	dialog := nodelink.ADBPair{Address: netip.AddrPortFrom(address.Unmap(), port).String(), Code: code}
	err := s.call(ctx, nodeID, nodelink.MethodADBPair, dialog, &answer)
	switch {
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return core.Problem(http.StatusConflict, olderNode, core.TooOld(core.NameOf(ctx, s.dependencies.Devices, nodeID), "pair with a phone"))
	case errors.Is(err, nodelink.ErrDisconnected):
		return errComputerLeft()
	case nodelink.HasCode(err, nodelink.CodeUnavailable), errors.Is(err, context.DeadlineExceeded):
		return errNobodyPairs
	case err != nil:
		return core.NodeError(err)
	case answer.IsTooOld:
		return s.errOlderADB(ctx, nodeID)
	case !answer.IsPaired:
		return core.Problem(http.StatusConflict, wrongCode, codeDetail)
	default:
		return nil
	}
}

func errComputerLeft() error {
	return core.Problem(http.StatusConflict, noComputer, leftDetail)
}
