package nodes

import (
	"context"
	"fmt"
	"slices"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	onlyPhoneApproves   = "only your phone or tablet can approve this"
	lostPhoneApproves   = "your phone has no access to the hub now. Give it back, or open tsynapse on another phone or tablet"
	noPhoneApproves     = "only a phone or tablet can approve this, and none of yours can do it now. Open tsynapse on one first"
	noPersonApproves    = "only a person can approve this, and this device has no owner"
	othersPhoneApproves = "only a phone or tablet can approve this. Open tsynapse once on yours"
	testPhoneApprovesNo = "this phone is for tests by agents, so an agent could approve this in your place. Turn that off first, or use another phone"
)

type Approver struct {
	DeviceID string `json:"deviceId"`
	Name     string `json:"name"`
}

type Approvers struct {
	MayApprove bool   `json:"mayApprove" doc:"Whether the calling device may approve what agents ask for, and what gives them or a computer more"`
	Refusal    string `json:"refusal,omitempty" doc:"Why it may not" translate:"yes"`
	Because    string `json:"because" enum:"phone,no-phone,setting,hub" doc:"Why computers may approve or may not. phone: only phones and tablets may. no-phone: no phone used the hub yet, so computers may. setting: the owner let computers approve. hub: TSYN_TRUST_FROM on the hub chooses the devices"`

	TrustRefusal string `json:"trustRefusal,omitempty" doc:"Why the calling device may not allow what lasts, such as a shell of a computer or a saved command. TSYN_TRUST_FROM decides that. Absent when it may" translate:"yes"`

	Items []Approver `json:"items" nullable:"false" doc:"The phones and tablets of the caller that may approve, and the devices that TSYN_TRUST_FROM names"`
}

func (s *Service) WhyNotApprover(ctx context.Context, caller identity.Caller) (string, error) {
	known, err := s.approversFor(ctx, caller)
	return known.Refusal, err
}

func (s *Service) WhyNotPhone(ctx context.Context, caller identity.Caller) (refusal string, canAsk bool, err error) {
	known, err := s.approversFor(ctx, caller)
	if err != nil || !caller.IsPerson() {
		return known.Refusal, false, err
	}
	devices, err := s.dependencies.Devices.List(ctx)
	if err != nil {
		return "", false, fmt.Errorf("list the phones that may approve: %w", err)
	}
	isOwnPhone := false
	for _, device := range devices {
		isCaller := device.ID == caller.DeviceID
		isListed := slices.ContainsFunc(known.Items, func(one Approver) bool { return one.DeviceID == device.ID })
		if !isPhone(device) || !isCaller && !isListed {
			continue
		}
		isNode, err := s.queries.HasLinked(ctx, device.ID)
		if err != nil {
			return "", false, fmt.Errorf("find out if a device is a node: %w", err)
		}
		isOwnPhone = isOwnPhone || isCaller && !isNode
		canAsk = canAsk || !isCaller && !isNode
	}
	switch {
	case isOwnPhone:
		return known.Refusal, canAsk, nil
	case canAsk:
		return onlyPhoneApproves, true, nil
	default:
		return noPhoneApproves, false, nil
	}
}

func (s *Service) approversFor(ctx context.Context, caller identity.Caller) (Approvers, error) {
	known := Approvers{Because: "phone", Items: []Approver{}}
	if !caller.IsPerson() {
		known.Refusal = noPersonApproves
		return known, nil
	}
	if s.trust.from.areKnownByID() || s.trust.from.group == config.TrustFromAny {
		known.Because = "hub"
	}
	around, err := s.approversAround(ctx, caller)
	if err != nil {
		return Approvers{}, err
	}
	known.Items = around.items
	if around.refusal == "" || around.refusal == testPhoneApprovesNo || around.refusal == controlledPhone {
		known.Refusal, known.MayApprove = around.refusal, around.refusal == ""
		return known, nil
	}
	settings, err := s.dependencies.Settings.Current(ctx)
	if err != nil {
		return Approvers{}, fmt.Errorf("read whether computers may approve: %w", err)
	}
	nobodyMay := len(around.items) == 0
	switch {
	case settings.ComputersApprove:
		known.Because, known.MayApprove = "setting", true
	case nobodyMay && around.isPhoneLost:
		known.Refusal = lostPhoneApproves
	case nobodyMay && around.hasOthersPhone && !s.trust.from.areKnownByID():
		known.Refusal = othersPhoneApproves
	case nobodyMay && !s.trust.from.areKnownByID():
		known.Because, known.MayApprove = "no-phone", true
	default:
		known.Refusal = around.refusal
	}
	return known, nil
}

type approversAround struct {
	items          []Approver
	refusal        string
	hasOthersPhone bool
	isPhoneLost    bool
}

func (s *Service) approversAround(ctx context.Context, caller identity.Caller) (approversAround, error) {
	devices, err := s.dependencies.Devices.List(ctx)
	if err != nil {
		return approversAround{}, fmt.Errorf("list the devices that may approve: %w", err)
	}
	around := approversAround{items: []Approver{}, refusal: onlyPhoneApproves}
	isControlled := s.dependencies.Devices.IsControlled(caller.DeviceID)
	for _, device := range devices {
		isCaller := device.ID == caller.DeviceID
		if !isCaller && (device.OwnerLogin == "" || device.BelongsToOther || !device.UsesHub) {
			continue
		}
		why, err := s.whyNotAmongApprovers(ctx, device)
		if err != nil {
			return approversAround{}, err
		}
		if isCaller {
			around.refusal = why
		}
		switch {
		case isCaller && why == "" && isControlled:
			around.refusal = controlledPhone
		case why != "" || !isPhone(device) && !s.trust.from.areKnownByID():
		case !isCaller && device.OwnerLogin != caller.Login:
			around.hasOthersPhone = true
		case isPhone(device) && device.HasNoAccess:
			around.isPhoneLost = true
		default:
			around.items = append(around.items, Approver{DeviceID: device.ID, Name: device.DisplayName()})
		}
	}
	return around, nil
}

func (s *Service) whyNotAmongApprovers(ctx context.Context, device core.Device) (string, error) {
	isForTests, err := s.testPhones.IsTestPhone(ctx, device.ID)
	if err != nil {
		return "", err
	}
	from := s.trust.from
	switch {
	case isForTests:
		return testPhoneApprovesNo, nil
	case from.areKnownByID() && slices.Contains(from.devices, device.ID), from.group == config.TrustFromAny:
		return "", nil
	case from.areKnownByID():
		return fmt.Sprintf("%s on the hub does not name this device", giversSetting), nil
	case !isPhone(device):
		return onlyPhoneApproves, nil
	}
	isNode, err := s.queries.HasLinked(ctx, device.ID)
	if err != nil {
		return "", fmt.Errorf("find out if a device is a node: %w", err)
	}
	if isNode {
		return onlyPhoneApproves, nil
	}
	return "", nil
}

func (s *Service) listApprovers(ctx context.Context, _ *core.Empty) (*core.Output[Approvers], error) {
	caller, _ := identity.FromContext(ctx)
	known, err := s.approversFor(ctx, caller)
	if err != nil {
		return nil, err
	}
	known.TrustRefusal, err = s.WhyNotGiver(ctx, caller)
	if err != nil {
		return nil, err
	}
	return &core.Output[Approvers]{Body: known}, nil
}
