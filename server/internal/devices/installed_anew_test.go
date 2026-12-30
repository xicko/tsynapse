package devices

import (
	"net/http"
	"testing"
	"time"

	"tailscale.com/ipn/ipnstate"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func anew(change func(peer *ipnstate.PeerStatus)) *ipnstate.PeerStatus {
	peer := peerOf("nANEW9CNTRL", "server-1", "linux", "100.64.0.9")
	change(peer)
	return peer
}

func TestAComputerThatWasInstalledAnewKeepsItsSettingsButNoRight(t *testing.T) {
	t.Parallel()
	same := func(*ipnstate.PeerStatus) {}
	cable, dock := cardOf("01", "Ethernet", nodelink.MediumWired), cardOf("02", "Dock", nodelink.MediumWired)
	for name, test := range map[string]struct {
		before []nodelink.WakeCard
		stays  bool
		now    func(peer *ipnstate.PeerStatus)
		card   nodelink.WakeCard
		want   string
	}{
		"with the same network card":        {[]nodelink.WakeCard{cable}, false, same, cable, "Attic"},
		"with another card":                 {[]nodelink.WakeCard{cable}, false, same, dock, ""},
		"with one card that others borrow":  {[]nodelink.WakeCard{cable, dock}, false, same, dock, ""},
		"while the other one is on as well": {[]nodelink.WakeCard{cable}, true, same, cable, ""},
		"with another system":               {[]nodelink.WakeCard{cable}, false, func(peer *ipnstate.PeerStatus) { peer.OS = "windows" }, cable, ""},
		"of somebody else":                  {[]nodelink.WakeCard{cable}, false, func(peer *ipnstate.PeerStatus) { ofOther(peer) }, cable, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			bench := newBench(t, server())
			bench.serverReports(test.before...)
			changed := bench.api.Patch("/devices/"+serverID+"/config", map[string]any{
				"name": "Attic", "adbPort": 5555, "alertsEnabled": false, "alwaysOn": "no",
			})
			if changed.Code != http.StatusOK {
				t.Fatalf("%d %s", changed.Code, changed.Body)
			}
			if _, err := bench.pool.Exec(t.Context(), "UPDATE device_configs SET agent_use = 'allow'"); err != nil {
				t.Fatal(err)
			}
			old := server()
			old.Online = test.stays
			present := anew(test.now)
			bench.sync(old, present)
			if err := bench.reportCards(string(present.ID), test.card); err != nil {
				t.Fatal(err)
			}
			config := bench.device(string(present.ID)).Config
			if config.Name != test.want {
				t.Fatalf("the settings are %+v, want the name %q", config, test.want)
			}
			if isTaken := config.ADBPort == 5555 && !config.AlertsEnabled && config.AlwaysOn == alwaysOnNo; isTaken != (test.want != "") {
				t.Errorf("the settings are %+v", config)
			}
			if config.AgentUse != "ask" {
				t.Errorf("agents may use it: %q", config.AgentUse)
			}
		})
	}
}

func TestAComputerThatWasThereBesideAnotherTakesNothingOver(t *testing.T) {
	t.Parallel()
	dock := cardOf("02", "Dock", nodelink.MediumWired)
	bench := newBench(t, server())
	bench.serverReports(dock)
	bench.change(serverID, map[string]any{"name": "Attic"})
	beside := anew(func(*ipnstate.PeerStatus) {})
	bench.sync(server(), beside)
	bench.clock.advance(time.Hour)
	bench.sync(server(), beside)
	bench.sync(offline(server()), beside)
	if err := bench.reportCards(string(beside.ID), dock); err != nil {
		t.Fatal(err)
	}
	if name := bench.device(string(beside.ID)).Config.Name; name != "" {
		t.Errorf("with a dock that both use it is called %q", name)
	}
}
