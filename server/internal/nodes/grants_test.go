package nodes

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var (
	phone  = identity.Caller{Login: "me@example.com", DeviceID: "nPHONE3CNTRL", DeviceName: "phone.example.ts.net"}
	tablet = identity.Caller{Login: "me@example.com", DeviceID: "nTABLET4CNTRL", DeviceName: "tablet.example.ts.net"}
	runner = identity.Caller{Tags: []string{"tag:server"}, DeviceID: "nRUNNER5CNTRL", DeviceName: "runner.example.ts.net"}
)

func newTrustHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t)
	h.fixture.Devices.Items = []core.Device{
		{ID: phone.DeviceID, OS: "android"},
		{ID: tablet.DeviceID, OS: "iOS"},
		{ID: laptop.DeviceID, OS: "linux"},
		{ID: server.DeviceID, OS: "macOS"},
		{ID: runner.DeviceID, OS: "android"},
	}
	return h
}

func (h *harness) ask(caller identity.Caller, method, path string) (status int, detail string) {
	h.t.Helper()
	return h.askWith(caller, method, path, "")
}

func (h *harness) askWith(caller identity.Caller, method, path, content string) (status int, detail string) {
	h.t.Helper()
	h.callers.Store(caller.DeviceID, caller)
	request, err := http.NewRequestWithContext(h.t.Context(), method, h.url+"/nodes/"+path, strings.NewReader(content))
	if err != nil {
		h.t.Fatal(err)
	}
	if content != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	request.Header.Set("Test-Caller", caller.DeviceID)
	response, err := h.client.Do(request)
	if err != nil {
		h.t.Fatal(err)
	}
	defer response.Body.Close()
	var problem struct {
		Detail string `json:"detail"`
	}
	if response.StatusCode >= http.StatusBadRequest {
		if err := json.NewDecoder(response.Body).Decode(&problem); err != nil {
			h.t.Fatal(err)
		}
	}
	return response.StatusCode, problem.Detail
}

func (h *harness) wantChange(caller identity.Caller, method, nodeID, capability string, want int, words ...string) {
	h.t.Helper()
	h.wantAnswer(caller, method, nodeID+"/trust/"+capability, want, words...)
}

func (h *harness) wantAnswer(caller identity.Caller, method, path string, want int, words ...string) {
	h.t.Helper()
	status, detail := h.ask(caller, method, path)
	if status != want {
		h.t.Fatalf("%s %s by %s = %d %q, want %d", method, path, caller.DeviceName, status, detail, want)
	}
	for _, word := range words {
		if !strings.Contains(detail, word) {
			h.t.Fatalf("%q does not mention %q", detail, word)
		}
	}
}

func holdTerminals() map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodTerminalOpen: func(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
			<-ctx.Done()
			return struct{}{}, nil
		},
	}
}

func (h *harness) linkWithTerminals(caller identity.Caller, told chan<- string) {
	h.t.Helper()
	handlers := holdTerminals()
	if told != nil {
		handlers[nodelink.MethodTrust] = func(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			told <- string(body)
			return struct{}{}, nil
		}
	}
	if err := h.dialWith(caller, handlers).greet(everything...); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) openTerminal(caller identity.Caller) *nodelink.Stream {
	h.t.Helper()
	stream, err := h.registry.Open(h.t.Context(), caller.DeviceID, nodelink.MethodTerminalOpen, nodelink.TerminalOpen{})
	if err != nil {
		h.t.Fatal(err)
	}
	h.t.Cleanup(stream.Close)
	return stream
}

func (h *harness) announced() []core.Message {
	return slices.DeleteFunc(h.fixture.Push.Sent(), func(message core.Message) bool {
		return strings.HasPrefix(message.Key, questionKey(""))
	})
}

func TestAPhoneAllowsAComputerWithoutANewLink(t *testing.T) {
	t.Parallel()
	h := newTrustHarness(t)
	h.fixture.Dependencies.Config.TrustedNodes = config.TrustedNodes{nodelink.CapabilityTerminal: {IDs: []string{server.DeviceID}}}
	h.restart()
	told := make(chan string, 4)
	h.linkWithTerminals(laptop, told)
	h.linkWithTerminals(server, nil)
	untouched := h.openTerminal(server)
	h.wantUsed(laptop, "battery", "files", "wake")

	h.wantChange(phone, http.MethodPut, laptop.DeviceID, "terminal", http.StatusNoContent)
	h.wantChange(phone, http.MethodPut, laptop.DeviceID, "terminal", http.StatusNoContent)
	h.wantUsed(laptop, "battery", "files", "terminal", "wake")
	if heard := until.Received(t, told); heard != `{"capabilities":["terminal"]}` || len(told) != 0 {
		t.Fatalf("the node heard %s and %d more", heard, len(told))
	}
	given := h.node(laptop).Trust.Given
	if len(given) != 1 || given[0].Capability != "terminal" || given[0].Source != sourceApp || given[0].By != "phone" || given[0].At == nil {
		t.Fatalf("given = %+v", given)
	}

	taken := h.openTerminal(laptop)
	h.wantChange(server, http.MethodDelete, laptop.DeviceID, "terminal", http.StatusNoContent)
	if err := taken.Result(t.Context(), nil); !nodelink.HasCode(err, nodelink.CodeForbidden) {
		t.Fatalf("the terminal ended with %v", err)
	}
	h.wantUsed(laptop, "battery", "files", "wake")
	if err := untouched.Send(t.Context(), nodelink.TerminalInput{}); err != nil {
		t.Fatalf("the terminal of another computer ended: %v", err)
	}

	want := []coretest.AuditEntry{
		{Action: allowAction, Target: "terminal:" + laptop.DeviceID, Outcome: core.Succeeded},
		{Action: withdrawAction, Target: "terminal:" + laptop.DeviceID, Outcome: core.Succeeded},
	}
	if entries := h.fixture.Audit.Entries(); !slices.Equal(entries, want) {
		t.Fatalf("audit = %+v", entries)
	}
	sent := h.announced()
	if len(sent) != 2 || !sent[0].Urgent || sent[0].ExcludeDeviceID != phone.DeviceID || !strings.Contains(sent[0].Body.String(), "allowed by phone") {
		t.Fatalf("sent = %+v", sent)
	}
}

func TestWhoAllowedHasTheNameThatTheOwnerChose(t *testing.T) {
	t.Parallel()
	h := newTrustHarness(t)
	h.link(laptop, everything...)
	h.nameDevice(laptop, "Reading corner")
	h.nameDevice(phone, "Pocket")
	h.wantChange(phone, http.MethodPut, laptop.DeviceID, "terminal", http.StatusNoContent)
	sent := h.announced()
	if len(sent) != 1 || sent[0].Title.String() != "Reading corner" || !strings.Contains(sent[0].Body.String(), "allowed by Pocket") {
		t.Fatalf("sent = %+v", sent)
	}
	h.nameDevice(phone, "Old phone")
	if given := h.node(laptop).Trust.Given; len(given) != 1 || given[0].By != "Old phone" {
		t.Fatalf("given = %+v", given)
	}
}

func (h *harness) nameDevice(caller identity.Caller, name string) {
	h.t.Helper()
	items := slices.Clone(h.fixture.Devices.Items)
	for index := range items {
		if items[index].ID == caller.DeviceID {
			items[index].OwnName = name
			h.fixture.Devices.Items = items
			return
		}
	}
	h.t.Fatalf("the hub does not know %s", caller.DeviceName)
}

func TestWhatWasAllowedStaysAfterARestart(t *testing.T) {
	t.Parallel()
	h := newTrustHarness(t)
	h.link(laptop, everything...).unlink()
	h.wantChange(phone, http.MethodPut, laptop.DeviceID, "adb", http.StatusNoContent)
	h.restart()
	h.run()
	node := h.link(laptop, everything...)
	h.wantUsed(laptop, "adb", "battery", "files", "wake")
	if err := node.offer(nodelink.Offer{Capabilities: []nodelink.Capability{nodelink.CapabilityADB, nodelink.CapabilityAgent}}); err != nil {
		t.Fatal(err)
	}
	h.wantUsed(laptop, "adb")
	namesake := identity.Caller{Login: laptop.Login, DeviceID: "nOTHER9CNTRL", DeviceName: laptop.DeviceName}
	h.link(namesake, everything...)
	h.wantUsed(namesake, "battery", "files", "wake")
}

func TestWhoMayAllow(t *testing.T) {
	t.Parallel()
	guest := identity.Caller{Login: "guest@example.com", DeviceID: phone.DeviceID, DeviceName: phone.DeviceName}
	for name, test := range map[string]struct {
		from   string
		logins []string
		caller identity.Caller
		want   int
		reason string
	}{
		"a phone":                              {"", nil, phone, http.StatusNoContent, ""},
		"a tablet":                             {"phones", []string{"me@example.com", "guest@example.com"}, tablet, http.StatusNoContent, ""},
		"a computer":                           {"", nil, server, http.StatusForbidden, "only a phone or tablet"},
		"any other computer":                   {"any", nil, server, http.StatusNoContent, ""},
		"a computer that is named":             {server.DeviceID, nil, server, http.StatusNoContent, ""},
		"a phone that is not named":            {server.DeviceID, nil, phone, http.StatusForbidden, "does not name this device"},
		"the computer itself":                  {"any", nil, laptop, http.StatusForbidden, "cannot allow itself"},
		"the computer itself, although named":  {laptop.DeviceID, nil, laptop, http.StatusForbidden, "cannot allow itself"},
		"a tagged machine":                     {"any", nil, runner, http.StatusForbidden, "no owner"},
		"a tagged machine, although named":     {runner.DeviceID, nil, runner, http.StatusForbidden, "no owner"},
		"nobody":                               {"none", nil, phone, http.StatusForbidden, "TSYN_TRUST_FROM=none"},
		"a phone of a hub with several people": {"", []string{"me@example.com", "guest@example.com"}, guest, http.StatusForbidden, "several people"},
		"a device that the hub does not know":  {"", nil, identity.Caller{Login: "me@example.com", DeviceID: "nNEW6CNTRL", DeviceName: "new"}, http.StatusForbidden, "only a phone or tablet"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h := newTrustHarness(t)
			if err := h.fixture.Dependencies.Config.TrustFrom.UnmarshalText([]byte(test.from)); err != nil {
				t.Fatal(err)
			}
			h.fixture.Dependencies.Config.AllowedLogins = test.logins
			h.restart()
			h.link(laptop, everything...)
			h.wantChange(test.caller, http.MethodPut, laptop.DeviceID, "terminal", test.want, test.reason)
			if used := slices.Contains(h.node(laptop).Capabilities, "terminal"); used != (test.want == http.StatusNoContent) {
				t.Fatalf("the hub uses the shell: %t", used)
			}
			if test.want == http.StatusForbidden {
				refused := coretest.AuditEntry{Action: allowAction, Target: "terminal:" + laptop.DeviceID, Outcome: core.Refused}
				if entries := h.fixture.Audit.Entries(); !slices.Equal(entries, []coretest.AuditEntry{refused}) {
					t.Fatalf("audit = %+v", entries)
				}
			}
		})
	}
}

func TestAPhoneThatRunsANodeMayNotAllow(t *testing.T) {
	t.Parallel()
	h := newTrustHarness(t)
	h.link(laptop, everything...)
	h.link(phone, nodelink.CapabilityBattery).unlink()
	h.wantChange(phone, http.MethodPut, laptop.DeviceID, "terminal", http.StatusForbidden, "is a computer of this hub itself")
}

func TestAPhoneForTestsMayNotAllow(t *testing.T) {
	t.Parallel()
	h := newTrustHarness(t)
	h.phones = testPhones{phone.DeviceID}
	h.link(laptop, everything...)
	h.wantChange(phone, http.MethodPut, laptop.DeviceID, "terminal", http.StatusForbidden, "for tests by agents")
	h.wantChange(tablet, http.MethodPut, laptop.DeviceID, "terminal", http.StatusNoContent)
	h.wantChange(phone, http.MethodDelete, laptop.DeviceID, "terminal", http.StatusNoContent)
}

func TestNoSettingLetsAPhoneForTestsAllow(t *testing.T) {
	t.Parallel()
	for _, from := range []string{"any", phone.DeviceID} {
		h := newTrustHarness(t)
		h.phones = testPhones{phone.DeviceID}
		if err := h.fixture.Dependencies.Config.TrustFrom.UnmarshalText([]byte(from)); err != nil {
			t.Fatal(err)
		}
		h.restart()
		h.link(laptop, everything...)
		h.wantChange(phone, http.MethodPut, laptop.DeviceID, "terminal", http.StatusForbidden, "for tests by agents")
	}
}

func TestOnlyWhatIsOfferedCanBeAllowed(t *testing.T) {
	t.Parallel()
	h := newTrustHarness(t)
	h.link(laptop, nodelink.CapabilityWake)
	h.wantChange(phone, http.MethodPut, laptop.DeviceID, "agent", http.StatusConflict, "does not offer that")
	h.wantChange(phone, http.MethodPut, "nNOBODY7CNTRL", "agent", http.StatusNotFound)
	h.wantChange(phone, http.MethodPut, laptop.DeviceID, "wake", http.StatusUnprocessableEntity)
}

func TestTheSettingOfTheHubWins(t *testing.T) {
	t.Parallel()
	h := newTrustHarness(t)
	h.link(laptop, everything...)
	h.wantChange(phone, http.MethodPut, laptop.DeviceID, "adb", http.StatusNoContent)

	h.trust("terminal:" + laptop.DeviceID)
	h.link(laptop, everything...)
	h.wantUsed(laptop, "adb", "battery", "files", "terminal", "wake")
	h.wantChange(phone, http.MethodPut, laptop.DeviceID, "terminal", http.StatusNoContent)
	h.wantChange(phone, http.MethodDelete, laptop.DeviceID, "terminal", http.StatusConflict, "TSYN_TRUSTED_NODES")
	h.wantUsed(laptop, "adb", "battery", "files", "terminal", "wake")
	given := h.node(laptop).Trust.Given
	if len(given) != 2 || given[0].Source != sourceApp || given[1].Source != sourceSetting || given[1].At != nil {
		t.Fatalf("given = %+v", given)
	}

	h.fixture.Dependencies.Config.TrustFrom.Group = config.TrustFromNone
	h.restart()
	h.link(laptop, everything...)
	h.wantUsed(laptop, "battery", "files", "terminal", "wake")
	if given := h.node(laptop).Trust.Given; len(given) != 1 {
		t.Fatalf("given = %+v", given)
	}
}

func TestAnOlderNodeLinksAgainToLearnThatItsAgentsAreUsed(t *testing.T) {
	t.Parallel()
	h := newTrustHarness(t)
	h.linkWithTerminals(laptop, nil)
	h.wantChange(phone, http.MethodPut, laptop.DeviceID, "terminal", http.StatusNoContent)
	open := h.openTerminal(laptop)
	if err := open.Send(t.Context(), nodelink.TerminalInput{}); err != nil {
		t.Fatalf("the link did not stay: %v", err)
	}
	h.wantChange(phone, http.MethodPut, laptop.DeviceID, "agent", http.StatusNoContent)
	until.True(h.t, "the link closes", func() bool { return len(h.registry.NodeIDs()) == 0 })
}
