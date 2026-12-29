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

	Items []Approver `json:"items" nullable:"false" doc:"The phones and tablets of the caller that may approve, and the devices that TSYN_TRUST_FROM names"`
}

func (s *Service) WhyNotApprover(ctx context.Context, caller identity.Caller) (string, error) {
	known, err := s.approversFor(ctx, caller)
	return known.Refusal, err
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
	devices, err := s.dependencies.Devices.List(ctx)
	if err != nil {
		return Approvers{}, fmt.Errorf("list the devices that may approve: %w", err)
	}
	refusal, hasOthersPhone := onlyPhoneApproves, false
	for _, device := range devices {
		isCaller := device.ID == caller.DeviceID
		if !isCaller && (device.OwnerLogin == "" || device.BelongsToOther || !device.UsesHub) {
			continue
		}
		why, err := s.whyNotAmongApprovers(ctx, device)
		if err != nil {
			return Approvers{}, err
		}
		if isCaller {
			refusal = why
		}
		switch {
		case why != "" || !isPhone(device) && !s.trust.from.areKnownByID():
		case !isCaller && device.OwnerLogin != caller.Login:
			hasOthersPhone = true
		default:
			known.Items = append(known.Items, Approver{DeviceID: device.ID, Name: device.DisplayName()})
		}
	}
	if refusal == "" || refusal == testPhoneApprovesNo || refusal == controlledPhone {
		known.Refusal, known.MayApprove = refusal, refusal == ""
		return known, nil
	}
	settings, err := s.dependencies.Settings.Current(ctx)
	if err != nil {
		return Approvers{}, fmt.Errorf("read whether computers may approve: %w", err)
	}
	switch {
	case settings.ComputersApprove:
		known.Because, known.MayApprove = "setting", true
	case len(known.Items) == 0 && hasOthersPhone && !s.trust.from.areKnownByID():
		known.Refusal = othersPhoneApproves
	case len(known.Items) == 0 && !s.trust.from.areKnownByID():
		known.Because, known.MayApprove = "no-phone", true
	default:
		known.Refusal = refusal
	}
	return known, nil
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
	return &core.Output[Approvers]{Body: known}, nil
}
