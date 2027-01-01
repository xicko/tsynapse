package nodes

import (
	"testing"

	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (h *harness) approvers(caller identity.Caller) Approvers {
	h.t.Helper()
	known, err := h.service.approversFor(h.t.Context(), caller)
	if err != nil {
		h.t.Fatal(err)
	}
	return known
}

func (h *harness) used(names ...identity.Caller) {
	h.t.Helper()
	for index, device := range h.fixture.Devices.Items {
		h.fixture.Devices.Items[index].OwnerLogin = phone.Login
		for _, name := range names {
			if device.ID == name.DeviceID {
				h.fixture.Devices.Items[index].UsesHub = true
			}
		}
	}
}

func TestWhoMayApprove(t *testing.T) {
	t.Parallel()
	guest := identity.Caller{Login: "guest@example.com", DeviceID: server.DeviceID}
	for name, test := range map[string]struct {
		from    string
		used    []identity.Caller
		tests   testPhones
		setting bool
		caller  identity.Caller
		because string
		may     bool
	}{
		"a phone":                        {"", []identity.Caller{phone}, nil, false, phone, "phone", true},
		"a computer":                     {"", []identity.Caller{phone}, nil, false, laptop, "phone", false},
		"a computer before any phone":    {"", nil, nil, false, laptop, "no-phone", true},
		"a computer of somebody else":    {"", []identity.Caller{phone}, nil, false, guest, "phone", false},
		"somebody else before any phone": {"", nil, nil, false, guest, "no-phone", true},
		"somebody else, by setting":      {"", []identity.Caller{phone}, nil, true, guest, "setting", true},
		"before the named phone":         {phone.DeviceID, nil, nil, false, laptop, "hub", false},
		"a computer beside a test phone": {"", []identity.Caller{phone}, testPhones{phone.DeviceID}, false, laptop, "no-phone", true},
		"a phone for tests":              {"", []identity.Caller{phone}, testPhones{phone.DeviceID}, false, phone, "phone", false},
		"a phone for tests, by setting":  {"", []identity.Caller{phone}, testPhones{phone.DeviceID}, true, phone, "phone", false},
		"a computer that the owner let":  {"", []identity.Caller{phone}, nil, true, laptop, "setting", true},
		"a phone where nobody trusts":    {"none", []identity.Caller{phone}, nil, false, phone, "phone", true},
		"a computer where nobody trusts": {"none", []identity.Caller{phone}, nil, false, laptop, "phone", false},
		"a named computer":               {laptop.DeviceID, []identity.Caller{phone, laptop}, nil, false, laptop, "hub", true},
		"a phone that is not named":      {laptop.DeviceID, []identity.Caller{phone, laptop}, nil, false, phone, "hub", false},
		"any device":                     {"any", []identity.Caller{phone}, nil, false, laptop, "hub", true},
		"a tagged machine":               {"any", []identity.Caller{phone}, nil, true, runner, "phone", false},
		"a device that is new":           {"", []identity.Caller{phone}, nil, false, identity.Caller{Login: phone.Login, DeviceID: "nNEW6CNTRL"}, "phone", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := newTrustHarness(t)
			if err := h.fixture.Dependencies.Config.TrustFrom.UnmarshalText([]byte(test.from)); err != nil {
				t.Fatal(err)
			}
			h.fixture.Settings.Values.ComputersApprove = test.setting
			h.phones = test.tests
			h.restart()
			h.used(test.used...)
			if got := h.approvers(test.caller); got.MayApprove != test.may || got.Because != test.because || (got.Refusal == "") != test.may {
				t.Fatalf("the hub says %+v", got)
			}
		})
	}
}

func TestWhatOnlyAPhoneAllows(t *testing.T) {
	t.Parallel()
	guest := identity.Caller{Login: "guest@example.com", DeviceID: server.DeviceID}
	for name, test := range map[string]struct {
		from    string
		used    []identity.Caller
		tests   testPhones
		setting bool
		isLost  bool
		runs    bool
		caller  identity.Caller
		refusal string
		canAsk  bool
	}{
		"a phone":                           {used: []identity.Caller{phone}, caller: phone},
		"a computer":                        {used: []identity.Caller{phone}, caller: laptop, refusal: onlyPhoneApproves, canAsk: true},
		"a computer that may approve":       {used: []identity.Caller{phone}, setting: true, caller: laptop, refusal: onlyPhoneApproves, canAsk: true},
		"a computer where any device may":   {from: "any", used: []identity.Caller{phone}, caller: laptop, refusal: onlyPhoneApproves, canAsk: true},
		"a named computer":                  {from: laptop.DeviceID, used: []identity.Caller{laptop}, caller: laptop, refusal: noPhoneApproves},
		"a computer before any phone":       {caller: laptop, refusal: noPhoneApproves},
		"a computer that may, and no phone": {setting: true, caller: laptop, refusal: noPhoneApproves},
		"a computer beside a test phone":    {used: []identity.Caller{phone}, tests: testPhones{phone.DeviceID}, caller: laptop, refusal: noPhoneApproves},
		"a computer beside a lost phone":    {used: []identity.Caller{phone}, isLost: true, caller: laptop, refusal: noPhoneApproves},
		"a computer beside a phone's node":  {used: []identity.Caller{phone}, runs: true, caller: laptop, refusal: noPhoneApproves},
		"a computer of somebody else":       {used: []identity.Caller{phone}, caller: guest, refusal: noPhoneApproves},
		"a phone for tests":                 {used: []identity.Caller{phone}, tests: testPhones{phone.DeviceID}, caller: phone, refusal: testPhoneApprovesNo},
		"a phone that runs a node":          {used: []identity.Caller{phone}, setting: true, runs: true, caller: phone, refusal: noPhoneApproves},
		"a machine":                         {used: []identity.Caller{phone}, setting: true, caller: runner, refusal: noPersonApproves},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := newTrustHarness(t)
			if err := h.fixture.Dependencies.Config.TrustFrom.UnmarshalText([]byte(test.from)); err != nil {
				t.Fatal(err)
			}
			h.fixture.Settings.Values.ComputersApprove = test.setting
			h.phones = test.tests
			h.restart()
			h.used(test.used...)
			for index, device := range h.fixture.Devices.Items {
				h.fixture.Devices.Items[index].HasNoAccess = test.isLost && device.ID == phone.DeviceID
			}
			if test.runs {
				h.link(phone, nodelink.CapabilityBattery).unlink()
			}
			refusal, canAsk, err := h.service.WhyNotPhone(t.Context(), test.caller)
			if err != nil || refusal != test.refusal || canAsk != test.canAsk {
				t.Fatalf("the hub says %q, %v, %v", refusal, canAsk, err)
			}
		})
	}
}

func TestAPhoneThatRunsANodeMayNotApprove(t *testing.T) {
	t.Parallel()
	h := newTrustHarness(t)
	h.used(phone, tablet)
	h.link(phone, nodelink.CapabilityBattery).unlink()
	if got := h.approvers(phone); got.MayApprove || len(got.Items) != 1 || got.Items[0].DeviceID != tablet.DeviceID {
		t.Fatalf("the hub says %+v", got)
	}
}

func TestAPhoneUnderRemoteControlAllowsNothing(t *testing.T) {
	t.Parallel()
	h := newTrustHarness(t)
	h.used(phone, tablet)
	letGo := h.fixture.Devices.Control(phone.DeviceID)
	if got := h.approvers(phone); got.MayApprove || got.Refusal != controlledPhone {
		t.Fatalf("a phone that a computer controls gets %+v", got)
	}
	if refusal, err := h.service.WhyNotGiver(t.Context(), phone); err != nil || refusal != controlledPhone {
		t.Fatalf("it gives trust: %q %v", refusal, err)
	}
	if got := h.approvers(laptop); got.MayApprove || len(got.Items) != 2 {
		t.Fatalf("the computer gets %+v", got)
	}
	letGo()
	if got := h.approvers(phone); !got.MayApprove {
		t.Fatalf("after the control it gets %+v", got)
	}
}

func TestALostPhoneLetsNoComputerApprove(t *testing.T) {
	t.Parallel()
	h := newTrustHarness(t)
	h.used(phone, tablet)
	for index, device := range h.fixture.Devices.Items {
		h.fixture.Devices.Items[index].HasNoAccess = device.ID == phone.DeviceID
	}
	if got := h.approvers(laptop); got.MayApprove || len(got.Items) != 1 || got.Items[0].DeviceID != tablet.DeviceID {
		t.Fatalf("beside a tablet the hub says %+v", got)
	}
	for index := range h.fixture.Devices.Items {
		h.fixture.Devices.Items[index].HasNoAccess = h.fixture.Devices.Items[index].UsesHub
	}
	if got := h.approvers(laptop); got.MayApprove || got.Refusal != lostPhoneApproves || len(got.Items) != 0 {
		t.Fatalf("without any phone the hub says %+v", got)
	}
}

func TestAComputerThatMayApproveHearsThatItMayNotAllowWhatLasts(t *testing.T) {
	t.Parallel()
	h := newTrustHarness(t)
	h.used()
	for name, test := range map[string]struct {
		caller identity.Caller
		mayNot bool
	}{
		"a computer": {laptop, true},
		"a phone":    {phone, false},
	} {
		answer, err := h.service.listApprovers(identity.WithCaller(t.Context(), test.caller), nil)
		if err != nil {
			t.Fatal(err)
		}
		if known := answer.Body; !known.MayApprove || (known.TrustRefusal != "") != test.mayNot {
			t.Errorf("%s hears %+v", name, known)
		}
	}
}
