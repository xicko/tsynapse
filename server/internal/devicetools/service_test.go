package devicetools

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type tailnet struct {
	coretest.Devices

	mutex  sync.Mutex
	awake  bool
	sleeps bool
	why    error
	woken  []string
}

type computers map[nodelink.Capability][]string

func (c computers) UsedFor(_ context.Context, capability nodelink.Capability) ([]string, error) {
	used, isKnown := c[capability]
	if !isKnown {
		return nil, errors.New("another capability")
	}
	return used, nil
}

func (n *tailnet) Wakeable(context.Context, string) error {
	return n.why
}

func (n *tailnet) WakeForAgent(_ context.Context, deviceID string) error {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	n.woken = append(n.woken, deviceID)
	n.awake = !n.sleeps
	return nil
}

func (n *tailnet) Find(ctx context.Context, deviceID string) (core.Device, error) {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	device, err := n.Devices.Find(ctx, deviceID)
	device.Online = device.Online || n.awake
	return device, err
}

func newTailnet() (*tailnet, *Service) {
	seen := time.Date(2026, 12, 24, 23, 5, 0, 0, time.FixedZone("", 2*60*60))
	known := &tailnet{}
	known.Items = []core.Device{
		{ID: "n1", Name: "desk.example.ts.net", OS: "linux", Online: true, AgentUse: core.AgentsAsk},
		{ID: "n2", Name: "attic.example.ts.net", OwnName: "Attic\n- desk", OS: "windows", LastSeenAt: seen, AgentUse: core.AgentsAsk},
		{ID: "n3", Name: "server.example.ts.net", OS: "linux", AgentUse: core.AgentsAllow},
		{ID: "n4", Name: "phone.example.ts.net", OwnName: "Twin", OS: "android", Online: true, AgentUse: core.AgentsAllow, ReceivesFiles: true, BatteryAt: seen, Battery: 40, Charging: true},
		{ID: "n5", Name: "tablet.example.ts.net", OwnName: "Twin", OS: "ios", AgentUse: core.AgentsAsk},
		{ID: "n6", Name: "diary.example.ts.net", OS: "macOS", AgentUse: core.AgentsNever},
		{ID: "n7", Name: "guest.example.ts.net", OS: "linux", AgentUse: core.AgentsAllow, BelongsToOther: true},
	}
	audit := &coretest.Audit{}
	service := New(core.Dependencies{Devices: known, Audit: audit, Logger: slog.New(slog.DiscardHandler)}, known, computers{nodelink.CapabilityFiles: {"n1", "n3", "n6"}, nodelink.CapabilityTerminal: {"n1", "n2", "n3", "n6", "n7"}}, &fakeReader{}, nil, Movers{})
	service.pace = pace{lookAgain: time.Millisecond, giveUp: 200 * time.Millisecond}
	return known, service
}

func ask(tool, device string, approved *nodelink.AgentCrewQuestion) core.DeviceAsk {
	arguments, _ := json.Marshal(nodelink.DeviceWakeAsk{Device: device})
	return core.DeviceAsk{NodeID: "n1", Tool: tool, Arguments: arguments, Approved: approved}
}

func TestTheListLeavesOutWhatAgentsMayNotSee(t *testing.T) {
	t.Parallel()
	known, service := newTailnet()
	answer, err := service.Use(t.Context(), ask(nodelink.DeviceList, "", nil))
	want := listOpening + `
- desk (linux): on, you run on it, ask
- attic "Attic\n- desk" (windows): off, last seen 2026-12-24 21:05 UTC, ask
- server (linux): off, takes files, allow
- phone "Twin" (android): on, battery 40 % and charging, takes files, allow
- tablet "Twin" (ios): off, ask`
	if err != nil || answer.Text != want {
		t.Fatalf("the list is %q, %v\nwant %q", answer.Text, err, want)
	}
	known.Items = known.Items[5:]
	if answer, err := service.Use(t.Context(), ask(nodelink.DeviceList, "", nil)); err != nil || answer.Text != noDevices {
		t.Fatalf("without a device: %+v, %v", answer, err)
	}
}

func TestADeviceIsWokenOnlyAfterAYes(t *testing.T) {
	t.Parallel()
	known, service := newTailnet()
	asked, err := service.Use(t.Context(), ask(nodelink.DeviceWake, "Attic", nil))
	want := nodelink.AgentCrewQuestion{Title: "Wake a device", Text: `device: attic "Attic\n- desk" (windows)`}
	if err != nil || asked.Question == nil || *asked.Question != want || len(known.woken) != 0 {
		t.Fatalf("the owner is asked %+v, %v, and %v is woken", asked.Question, err, known.woken)
	}
	other := nodelink.AgentCrewQuestion{Title: want.Title, Text: "device: tablet (ios)"}
	if again, err := service.Use(t.Context(), ask(nodelink.DeviceWake, "attic", &other)); err != nil || again.Question == nil || len(known.woken) != 0 {
		t.Fatalf("a yes for another device counts: %+v, %v", again, err)
	}
	done, err := service.Use(t.Context(), ask(nodelink.DeviceWake, "attic.example.ts.net", &want))
	if err != nil || done.Text != "attic is on now." || !slices.Equal(known.woken, []string{"n2"}) {
		t.Fatalf("after the yes: %+v, %v, woken %v", done, err, known.woken)
	}
}

func TestADeviceThatIsAllowedIsWokenAtOnce(t *testing.T) {
	t.Parallel()
	known, service := newTailnet()
	known.sleeps = true
	answer, err := service.Use(t.Context(), ask(nodelink.DeviceWake, "server", nil))
	if err != nil || !strings.Contains(answer.Text, "is not on yet") || !slices.Equal(known.woken, []string{"n3"}) {
		t.Fatalf("answered %+v, %v, woken %v", answer, err, known.woken)
	}
}

func TestWhatCannotBeWokenAsksNobody(t *testing.T) {
	t.Parallel()
	known, service := newTailnet()
	known.why = huma.Error422UnprocessableEntity("no network card of this device is known yet")
	for name, want := range map[string]error{
		"attic": core.AgentRefusalError("No network card of this device is known yet."),
		"diary": errUnknownDevice, "guest": errUnknownDevice, "n2": errUnknownDevice, "twin": errSeveralDevices, " ": errNoDeviceNamed,
	} {
		if answer, err := service.Use(t.Context(), ask(nodelink.DeviceWake, name, nil)); !errors.Is(err, want) || answer.Question != nil {
			t.Errorf("%q: %+v, %v, want %v", name, answer, err, want)
		}
	}
	if answer, err := service.Use(t.Context(), ask(nodelink.DeviceWake, "desk", nil)); err != nil || answer.Text != "desk is on already." {
		t.Errorf("a device that is on: %+v, %v", answer, err)
	}
	if _, err := service.Use(t.Context(), core.DeviceAsk{Tool: nodelink.DeviceWake, Arguments: json.RawMessage(`{"device":7}`)}); !errors.Is(err, errBadArguments) {
		t.Errorf("wrong arguments: %v", err)
	}
	if _, err := service.Use(t.Context(), ask("read_diary", "", nil)); !errors.Is(err, errUnknownTool) {
		t.Errorf("an unknown tool: %v", err)
	}
	if len(known.woken) != 0 {
		t.Errorf("woken %v", known.woken)
	}
}
