package devices

import (
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func TestChangeConfig(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone(), server())
	character, characterOfServer := bench.device(phoneID).Config.Character, bench.device(serverID).Config.Character
	steps := []struct {
		change map[string]any
		want   DeviceConfig
		silent bool
	}{
		{map[string]any{"alertsEnabled": false}, DeviceConfig{BatterySyncEnabled: true}, false},
		{map[string]any{"macAddress": "00-00-5E-00-53-0A"}, DeviceConfig{BatterySyncEnabled: true, MACAddress: "00:00:5e:00:53:0a"}, false},
		{map[string]any{"macAddress": "00:00:5e:00:53:0a"}, DeviceConfig{BatterySyncEnabled: true, MACAddress: "00:00:5e:00:53:0a"}, true},
		{map[string]any{"adbPort": 5555, "batterySyncEnabled": false}, DeviceConfig{MACAddress: "00:00:5e:00:53:0a", ADBPort: 5555}, false},
		{map[string]any{}, DeviceConfig{MACAddress: "00:00:5e:00:53:0a", ADBPort: 5555}, true},
		{map[string]any{"macAddress": "", "adbPort": 0}, DeviceConfig{}, false},
		{map[string]any{"macAddress": "", "adbPort": 0}, DeviceConfig{}, true},
		{map[string]any{"name": "  Pocket\n phone "}, DeviceConfig{Name: "Pocket phone"}, false},
		{map[string]any{"alertsEnabled": true}, DeviceConfig{Name: "Pocket phone", AlertsEnabled: true}, false},
		{map[string]any{"name": " "}, DeviceConfig{AlertsEnabled: true}, false},
		{map[string]any{"language": "mn"}, DeviceConfig{AlertsEnabled: true, Language: "mn"}, false},
		{map[string]any{"language": "mn"}, DeviceConfig{AlertsEnabled: true, Language: "mn"}, true},
		{map[string]any{"alertsEnabled": false}, DeviceConfig{Language: "mn"}, false},
		{map[string]any{"language": ""}, DeviceConfig{}, false},
	}
	for _, step := range steps {
		step.want.AgentUse, step.want.AlwaysOn, step.want.Character = core.AgentsAsk, alwaysOnAutomatic, character
		response := bench.api.Patch("/devices/"+phoneID+"/config", step.change)
		coretest.WantStatus(t, response.Code, http.StatusOK)
		if got := coretest.Decode[DeviceConfig](t, response.Body.Bytes()); got != step.want {
			t.Fatalf("%v answered %+v, want %+v", step.change, got, step.want)
		}
		if got := bench.device(phoneID).Config; got != step.want {
			t.Fatalf("%v stored %+v, want %+v", step.change, got, step.want)
		}
		if step.silent {
			bench.wantEvents()
		} else {
			bench.wantEvents(updated(phoneID))
		}
	}
	if got := bench.device(serverID).Config; got != (DeviceConfig{BatterySyncEnabled: true, AlertsEnabled: true, AgentUse: core.AgentsAsk, AlwaysOn: alwaysOnAutomatic, Character: characterOfServer}) {
		t.Fatalf("another device changed to %+v", got)
	}
}

func TestAnOwnNameReplacesTheOneOfTheTailnet(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	before := bench.device(phoneID)
	rename := func(name string) {
		coretest.WantStatus(t, bench.api.Patch("/devices/"+phoneID+"/config", map[string]any{"name": name}).Code, http.StatusOK)
	}
	rename("Dr. Pocket")
	named := bench.device(phoneID)
	if named.DisplayName != "Dr. Pocket" || named.Name != before.Name {
		t.Fatalf("listed %q, %q", named.DisplayName, named.Name)
	}
	found, err := bench.service.Find(t.Context(), phoneID)
	if err != nil || found.DisplayName() != "Dr. Pocket" {
		t.Fatalf("found %+v, %v", found, err)
	}
	rename("")
	if got := bench.device(phoneID).DisplayName; got != before.DisplayName {
		t.Fatalf("without an own name it is %q, want %q", got, before.DisplayName)
	}
}

func TestRefusedConfig(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	before := bench.device(phoneID).Config
	for _, change := range []map[string]any{
		{"macAddress": "00:00:5e:00:53"},
		{"macAddress": "00:00:5e-00:53-01"},
		{"macAddress": "00:00:5e:00:53:01:02:03"},
		{"macAddress": "00:00:5e:00:53:zz"},
		{"adbPort": 65536},
		{"adbPort": -1},
		{"name": strings.Repeat("é", 65)},
		{"batterySyncEnabled": "yes"},
		{"language": "Монгол"},
		{"language": "mn_MN"},
		{"unknown": true},
	} {
		if response := bench.api.Patch("/devices/"+phoneID+"/config", change); response.Code != http.StatusUnprocessableEntity {
			t.Errorf("%v answered %d", change, response.Code)
		}
	}
	bench.wantEvents()
	if got := bench.device(phoneID).Config; got != before {
		t.Fatalf("a refused change stored %+v", got)
	}
}

func TestRacingConfigChangesKeepEachOther(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	character := bench.device(phoneID).Config.Character
	for range 10 {
		var group sync.WaitGroup
		for _, change := range []map[string]any{{"adbPort": 5555}, {"macAddress": "00:00:5e:00:53:01"}, {"alertsEnabled": false}} {
			group.Go(func() { bench.api.Patch("/devices/"+phoneID+"/config", change) })
		}
		group.Wait()
		want := DeviceConfig{BatterySyncEnabled: true, MACAddress: "00:00:5e:00:53:01", ADBPort: 5555, AgentUse: core.AgentsAsk, AlwaysOn: alwaysOnAutomatic, Character: character}
		if got := bench.device(phoneID).Config; got != want {
			t.Fatalf("config = %+v, want %+v", got, want)
		}
		bench.change(phoneID, map[string]any{"adbPort": 0, "macAddress": "", "alertsEnabled": true})
	}
}

func TestCoreDevice(t *testing.T) {
	t.Parallel()
	mobile := phone()
	mobile.TailscaleIPs[0], mobile.TailscaleIPs[1] = mobile.TailscaleIPs[1], mobile.TailscaleIPs[0]
	bench := newBench(t, mobile)
	bench.change(phoneID, map[string]any{"adbPort": 5555, "alertsEnabled": false})

	got, err := bench.service.Find(t.Context(), phoneID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Address.String() != "100.64.0.2" || got.ADBPort != 5555 {
		t.Errorf("device = %+v", got)
	}
	if got.AlertsEnabled || !got.BatterySync || !got.Online || got.OS != "android" || got.Hostname != "phone-host" || got.Name != "phone.example.ts.net" || got.OwnerLogin != "me@example.com" {
		t.Errorf("device = %+v", got)
	}
	listed, err := bench.service.List(t.Context())
	if err != nil || len(listed) != 2 || listed[1] != got {
		t.Errorf("List() = %+v, %v", listed, err)
	}
}

func TestADeviceSpeaksWhatItsAppToldOrEnglish(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	for _, step := range []struct {
		tag  string
		want wording.Language
	}{{"", wording.English}, {"mn-MN", wording.Mongolian}, {"fi", wording.English}} {
		coretest.WantStatus(t, bench.api.Patch("/devices/"+phoneID+"/config", map[string]any{"language": step.tag}).Code, http.StatusOK)
		if found, err := bench.service.Find(t.Context(), phoneID); err != nil || found.Language != step.want {
			t.Errorf("told %q, the device speaks %v, %v", step.tag, found.Language, err)
		}
	}
}

func TestOnlyAPersonChangesTheAlertsOfADevice(t *testing.T) {
	t.Parallel()
	bench := newBench(t, phone())
	machine := coretest.Serve(t, bench.service, coretest.Machine)
	config := "/devices/" + phoneID + "/config"
	for _, change := range []map[string]any{{"alertsEnabled": false}, {"alwaysOn": "no"}} {
		coretest.WantStatus(t, machine.Patch(config, change).Code, http.StatusForbidden)
	}
	coretest.WantStatus(t, machine.Patch(config, map[string]any{"language": "mn"}).Code, http.StatusOK)
	found, err := bench.service.Find(t.Context(), phoneID)
	if err != nil || !found.AlertsEnabled {
		t.Fatalf("a machine turned the alerts of a device off: %+v, %v", found, err)
	}
}
