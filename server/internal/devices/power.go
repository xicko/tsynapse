package devices

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	powerAuditAction   = "device.power."
	powerTimeout       = 10 * time.Second
	lockTimeout        = 20 * time.Second
	powerCheckInterval = 2 * time.Second
	powerBodyLimit     = 4 << 10
	powerReasonLimit   = 300
)

type ChangePowerInput struct {
	PathInput
	Body struct {
		Action       nodelink.PowerAction `json:"action" enum:"sleep,shut-down,restart,lock"`
		Force        bool                 `json:"force,omitempty" doc:"Closes programs that refuse to end. Unsaved work in them is lost. Only for shut-down and restart"`
		IncludingHub bool                 `json:"includingHub,omitempty" doc:"Needed for the computer that the hub runs on, because nothing answers after that"`
	}
}

type Power struct {
	Actions []nodelink.PowerAction `json:"actions" nullable:"false" enum:"sleep,shut-down,restart,lock"`
	Missing []MissingPower         `json:"missing" nullable:"false"`
	Forces  bool                   `json:"forces" doc:"True when it can close programs that refuse to end"`
	WakeUp  WakeUp                 `json:"wakeUp" enum:"likely,unsure,no-card,no-node,turned-off" doc:"Whether wake-on-LAN could bring it back: likely when another computer on its network is connected now, unsure when only computers elsewhere are, no-card when its network card is not known, no-node when no other computer can send the packets now, turned-off when waking is off in the settings"`
}

type MissingPower struct {
	Action nodelink.PowerAction `json:"action" enum:"sleep,shut-down,restart,lock"`
	Reason string               `json:"reason" doc:"Why this computer cannot do it"`
}

type WakeUp string

const (
	wakeUpLikely    WakeUp = "likely"
	wakeUpUnsure    WakeUp = "unsure"
	wakeUpNoCard    WakeUp = "no-card"
	wakeUpNoNode    WakeUp = "no-node"
	wakeUpTurnedOff WakeUp = "turned-off"
)

type PowerChange struct {
	Action    nodelink.PowerAction `json:"action" enum:"sleep,shut-down,restart"`
	Forced    bool                 `json:"forced"`
	StartedAt time.Time            `json:"startedAt"`
	State     powerState           `json:"state" enum:"leaving,gone,stayed,failed" doc:"leaving until the computer has left, gone until it is back, stayed when it is still there after a minute, failed when it said that it cannot"`
	Reason    string               `json:"reason,omitempty" doc:"What the computer said when it failed"`
	Blocked   bool                 `json:"blocked,omitempty" doc:"True when a program or a person there stopped it, so that force may help"`
}

func (s *Service) postPower(ctx context.Context, input *ChangePowerInput) (*core.Empty, error) {
	request := nodelink.PowerChange{Action: input.Body.Action, Force: input.Body.Force}
	if request.Force && !request.Action.EndsPrograms() {
		return nil, huma.Error422UnprocessableEntity("only shut-down and restart can be forced")
	}
	row, err := s.find(ctx, input.DeviceID)
	if err != nil {
		return nil, toProblem(err)
	}
	ctx = context.WithoutCancel(ctx)
	outcome, err := s.changePower(ctx, row.Device.ID, request, input.Body.IncludingHub)
	action := powerAuditAction + string(request.Action)
	if request.Force {
		action += ".forced"
	}
	if auditErr := s.dependencies.Audit.Record(ctx, action, row.Device.ID, outcome); auditErr != nil {
		s.dependencies.Logger.Error("record a change of power", "device", row.Device.ID, "error", auditErr)
	}
	return &core.Empty{}, err
}

func (s *Service) changePower(ctx context.Context, deviceID string, request nodelink.PowerChange, includingHub bool) (core.Outcome, error) {
	if request.Action == nodelink.PowerLock {
		return s.lockScreen(ctx, deviceID, request)
	}
	if s.hostsHub(deviceID) && !includingHub {
		return core.Refused, huma.Error409Conflict("the hub runs on this computer, so nothing in the app works after that. Confirm it to do it anyway")
	}
	undo, repeated := s.power.begin(deviceID, request, s.dependencies.Now())
	if repeated {
		return core.Succeeded, nil
	}
	if err := s.askForPower(ctx, deviceID, request, powerTimeout); err != nil {
		undo()
		return core.Failed, err
	}
	s.publishUpdate(deviceID)
	select {
	case s.powerStarted <- struct{}{}:
	default:
	}
	return core.Succeeded, nil
}

func (s *Service) lockScreen(ctx context.Context, deviceID string, request nodelink.PowerChange) (core.Outcome, error) {
	if err := s.askForPower(ctx, deviceID, request, lockTimeout); err != nil {
		return core.Failed, err
	}
	return core.Succeeded, nil
}

func (s *Service) askForPower(ctx context.Context, deviceID string, request nodelink.PowerChange, patience time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	return core.NodeError(s.dependencies.Nodes.Call(ctx, deviceID, nodelink.MethodPowerChange, request, nil))
}

func (s *Service) hostsHub(deviceID string) bool {
	hub := s.hubDevice.Load()
	return hub != nil && *hub == deviceID
}

func (s *Service) isPowerLinked(deviceID string) bool {
	return slices.Contains(s.dependencies.Nodes.WithCapability(nodelink.CapabilityPower), deviceID)
}

func (s *Service) NodeChanged(_ context.Context, nodeID string, used []nodelink.Capability) {
	isBack := s.power.forget(nodeID)
	isOff := !slices.Contains(used, nodelink.CapabilityPower) && s.power.forgetOffer(nodeID)
	if isBack || isOff {
		s.publishUpdate(nodeID)
	}
}

func (s *Service) offerHandler(nodeID string) nodelink.Handler {
	return func(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
		var offer nodelink.PowerOffer
		if len(body) > powerBodyLimit || json.Unmarshal(body, &offer) != nil {
			return nil, nodelink.Errorf(nodelink.CodeInvalid, "the offer is not valid")
		}
		s.power.setOffer(nodeID, onlyKnown(offer))
		s.publishUpdate(nodeID)
		return struct{}{}, nil
	}
}

func onlyKnown(offer nodelink.PowerOffer) nodelink.PowerOffer {
	known := nodelink.PowerOffer{Forces: offer.Forces}
	for _, action := range nodelink.PowerActions {
		if slices.Contains(offer.Actions, action) {
			known.Actions = append(known.Actions, action)
			continue
		}
		index := slices.IndexFunc(offer.Missing, func(missing nodelink.MissingPower) bool { return missing.Action == action })
		if index >= 0 {
			known.Missing = append(known.Missing, nodelink.MissingPower{Action: action, Reason: shortened(offer.Missing[index].Reason)})
		}
	}
	return known
}

func shortened(reason string) string {
	letters := []rune(reason)
	if len(letters) <= powerReasonLimit {
		return reason
	}
	return string(letters[:powerReasonLimit]) + "…"
}

func (s *Service) failureHandler(nodeID string) nodelink.Handler {
	return func(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
		var failed nodelink.PowerFailed
		if len(body) > powerBodyLimit || json.Unmarshal(body, &failed) != nil {
			return nil, nodelink.Errorf(nodelink.CodeInvalid, "the failure is not valid")
		}
		failed.Reason = shortened(failed.Reason)
		if s.power.fail(nodeID, failed) {
			s.publishUpdate(nodeID)
		}
		return struct{}{}, nil
	}
}

func (s *Service) followPower(ctx context.Context) {
	for {
		var check <-chan time.Time
		if s.power.isOpen() {
			check = time.After(s.powerInterval)
		}
		select {
		case <-ctx.Done():
			return
		case <-s.powerStarted:
		case <-check:
			s.lookAtPower()
		}
	}
}

func (s *Service) lookAtPower() {
	for _, deviceID := range s.power.advance(s.dependencies.Now(), s.isPowerLinked) {
		s.publishUpdate(deviceID)
	}
}

func (s *Service) noteReturns(observed []store.Device) {
	for _, device := range observed {
		if s.power.sees(device.ID, device.Online) {
			s.publishUpdate(device.ID)
		}
	}
}

func (s *Service) toPowerChange(deviceID string) *PowerChange {
	change := s.power.of(deviceID)
	if change == nil {
		return nil
	}
	return &PowerChange{
		Action:    change.request.Action,
		Forced:    change.request.Force,
		StartedAt: change.startedAt,
		State:     change.state,
		Reason:    change.reason,
		Blocked:   change.blocked,
	}
}

func (s *Service) toPower(row store.GetDeviceRow, cards []store.DeviceCard, wakes bool) *Power {
	offer, known := s.power.offerOf(row.Device.ID)
	if !known || !s.isPowerLinked(row.Device.ID) {
		return nil
	}
	power := &Power{
		Actions: append([]nodelink.PowerAction{}, offer.Actions...),
		Missing: make([]MissingPower, 0, len(offer.Missing)),
		Forces:  offer.Forces,
		WakeUp:  s.wakeUpOf(row, cards, wakes),
	}
	for _, missing := range offer.Missing {
		power.Missing = append(power.Missing, MissingPower(missing))
	}
	return power
}

func (s *Service) wakeUpOf(row store.GetDeviceRow, cards []store.DeviceCard, wakes bool) WakeUp {
	if !wakes {
		return wakeUpTurnedOff
	}
	if len(wakeAddresses(row.MacAddress.String(), cards)) == 0 {
		return wakeUpNoCard
	}
	found := wakeUpNoNode
	for _, nodeID := range s.dependencies.Nodes.WithCapability(nodelink.CapabilityWake) {
		if nodeID == row.Device.ID {
			continue
		}
		if len(sharedNetworks(cards, s.networks.of(nodeID))) > 0 {
			return wakeUpLikely
		}
		found = wakeUpUnsure
	}
	return found
}

func (s *Service) wakes(ctx context.Context) (bool, error) {
	settings, err := s.dependencies.Settings.Current(ctx)
	if err != nil {
		return false, fmt.Errorf("read whether waking is on: %w", err)
	}
	return settings.WakeEnabled, nil
}
