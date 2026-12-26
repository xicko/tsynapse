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

func (s *Service) pair(ctx context.Context, input *PairADBInput) (*core.Output[ADBPairing], error) {
	device, err := s.dependencies.Devices.Find(ctx, input.DeviceID)
	if errors.Is(err, core.ErrNotFound) {
		return nil, huma.Error404NotFound("the device does not exist")
	}
	if err != nil {
		return nil, fmt.Errorf("find the device to pair: %w", err)
	}
	if !strings.EqualFold(device.OS, "android") || !device.Address.IsValid() {
		return nil, huma.Error409Conflict("only an Android device can be paired")
	}
	if device.ADBPort == int(input.Body.Port) {
		s.record(ctx, "adb.pair", device.ID, core.Refused)
		return nil, core.Problem(http.StatusConflict, otherPort, otherDetail)
	}
	paired, err := s.pairAnywhere(ctx, device, input.Body.Port, input.Body.Code)
	s.record(ctx, "adb.pair", device.ID, outcomeOf(err))
	if err != nil {
		return nil, err
	}
	s.learn(ctx, device.ID, paired.NodeID, stateReady)
	return &core.Output[ADBPairing]{Body: paired}, nil
}

func (s *Service) pairAnywhere(ctx context.Context, device core.Device, port uint16, code string) (ADBPairing, error) {
	order := s.orderFor(ctx, device.ID)
	known, unknown := order.allowedFirst(s.linkedNodes())
	nodeIDs := slices.Concat(unknown, known)
	nodeID, err := s.pairAt(ctx, nodeIDs, nodelink.ADBPair{Address: netip.AddrPortFrom(device.Address.Unmap(), port).String(), Code: code})
	if !errors.Is(err, errNobodyPairs) {
		return ADBPairing{NodeID: nodeID}, err
	}
	beside := slices.DeleteFunc(nodeIDs, func(nodeID string) bool { return !slices.Contains(order.beside, nodeID) })
	if len(beside) == 0 || !device.PlaceAddress.IsValid() {
		return ADBPairing{}, core.Problem(http.StatusConflict, notPairing, onlyTailnetDetail+dialogDetail)
	}
	nodeID, err = s.pairAt(ctx, beside, nodelink.ADBPair{Address: netip.AddrPortFrom(device.PlaceAddress.Unmap(), port).String(), Code: code})
	if errors.Is(err, errNobodyPairs) {
		return ADBPairing{}, core.Problem(http.StatusConflict, notPairing, nowhereDetail+dialogDetail)
	}
	return ADBPairing{NodeID: nodeID, InItsNetwork: err == nil}, err
}

func (s *Service) pairAt(ctx context.Context, nodeIDs []string, dialog nodelink.ADBPair) (string, error) {
	problem := errNoNode()
	for _, nodeID := range nodeIDs {
		paired, err := s.pairOn(ctx, nodeID, dialog)
		switch {
		case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
			detail := s.nameOf(ctx, nodeID) + " runs an older version of tsyn, which cannot pair. Update it."
			problem = core.Problem(http.StatusConflict, olderNode, detail)
		case errors.Is(err, nodelink.ErrDisconnected):
		case nodelink.HasCode(err, nodelink.CodeUnavailable), errors.Is(err, context.DeadlineExceeded):
			return "", errNobodyPairs
		case err != nil:
			return "", core.NodeError(err)
		case !paired:
			return "", core.Problem(http.StatusConflict, wrongCode, codeDetail)
		default:
			return nodeID, nil
		}
	}
	return "", problem
}

func (s *Service) pairOn(ctx context.Context, nodeID string, dialog nodelink.ADBPair) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, pairTimeout)
	defer cancel()
	var answer nodelink.ADBPaired
	err := s.call(ctx, nodeID, nodelink.MethodADBPair, dialog, &answer)
	return answer.IsPaired, err
}
