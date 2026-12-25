package importer

import (
	"net/http"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/devices"
	"github.com/xicko/tsynapse/server/internal/importer/tsync"
	"github.com/xicko/tsynapse/server/internal/notifications"
)

func TestAddresses(t *testing.T) {
	t.Parallel()
	if address, err := parseAddress(" 00005E005301 "); address.String() != "00:00:5e:00:53:01" {
		t.Errorf("parseAddress() with spaces = %v, %v", address, err)
	}
	for text, want := range map[string]string{
		"00:00:5e:00:53:01": "00:00:5e:00:53:01", "00-00-5E-00-53-01": "00:00:5e:00:53:01", "00005E005301": "00:00:5e:00:53:01",
		"0000.5e00.5301": "00:00:5e:00:53:01", "00:00:5e:00:53": "", "00:00:5e:00:53:0g": "", "00:00:5e:00:53:01:02:03": "",
		"00:00:00:00:00:00": "", "é0000000000": "", "none": "",
	} {
		address, err := parseAddress(text)
		if address.String() != want || (err == nil) != (want != "") {
			t.Errorf("parseAddress(%q) = %v, %v, want %q", text, address, err, want)
		}
	}
}

func TestSettingsOfDevicesReachTheHub(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.insert(tsync.DeviceConfigs,
		bson.M{"_id": laptop, "batterySync": "no", "windowsConfig": bson.M{"macAddress": "broken"}, "androidConfig": bson.M{"adb": bson.M{"port": 70000}}},
		bson.M{"_id": 1002, "batterySync": false, "windowsConfig": "none", "androidConfig": bson.M{"adb": bson.M{"port": "5555"}}},
	)
	planned, report := w.dry().run(), w.run()
	want := counts{found: 2, imported: 1, present: 1}
	if countsOf(planned)[kindDevices] != want || countsOf(report)[kindDevices] != want {
		t.Fatalf("planned %+v, counted %+v, want %+v", countsOf(planned)[kindDevices], countsOf(report)[kindDevices], want)
	}
	w.wantNote(report, kindDevices, laptop, "MAC address")
	w.wantNote(report, kindDevices, laptop, "port for adb")
	api := coretest.Serve(t, devices.New(w.fixture.Dependencies), coretest.Caller)
	response := api.Get("/devices/" + phoneID)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	config := coretest.Decode[devices.Device](t, response.Body.Bytes()).Config
	if config.BatterySyncEnabled || !config.AlertsEnabled || config.ADBPort != 5555 || config.MACAddress != "" {
		t.Errorf("the hub has %+v", config)
	}
}

func TestADeviceThatLeavesDuringTheImportIsSkipped(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	current, err := w.importer.prepare(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer current.close()
	w.execute("UPDATE devices SET removed_at = now() WHERE id = $1", phoneID)
	decision, err := current.takeMuted(t.Context(), phone)
	if err != nil || decision.reason != reasonNoDevice {
		t.Errorf("takeMuted() = %+v, %v, want it skipped", decision, err)
	}
	if w.count("SELECT count(*) FROM device_configs") != 0 || w.count("SELECT count(*) FROM tsync_imports") != 0 {
		t.Error("the import stored something for the device")
	}
}

func TestAMissingSettingCountsLikeInTsync(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		document     bson.M
		want         counts
		alerts, wake bool
	}{
		"nothing chosen":      {bson.M{"alert": bson.M{}, "wol": bson.M{"enabled": "yes"}}, counts{found: 2, imported: 1, skipped: 1}, false, true},
		"only waking":         {bson.M{"wol": bson.M{"enabled": false, "port": 2500}}, counts{found: 2, imported: 1, skipped: 1}, false, false},
		"alerts switched on":  {bson.M{"alert": bson.M{"enabled": true}}, counts{found: 2, present: 1, skipped: 1}, true, true},
		"no settings at all":  {nil, counts{found: 1, skipped: 1}, true, true},
		"alerts that are odd": {bson.M{"alert": bson.A{1}}, counts{found: 2, imported: 1, skipped: 1}, false, true},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.insert(tsync.Settings, bson.M{"_id": "other", "alert": bson.M{"enabled": false, "denylist": bson.A{laptop}}})
			if test.document != nil {
				test.document["_id"] = settingsID
				w.insert(tsync.Settings, test.document)
			}
			for _, world := range []*world{w.dry(), w} {
				report := world.run()
				if got := countsOf(report)[kindSettings]; got != test.want {
					t.Errorf("counted %+v, want %+v", got, test.want)
				}
				if got := countsOf(report)[kindMuted]; got != (counts{}) {
					t.Errorf("muted devices of a foreign document counted as %+v", got)
				}
				if test.want.imported == 1 {
					w.wantNote(report, kindSettings, settingsID, "alerts are off in tsync")
				}
				if remarks := strings.Join(report.Remarks, " "); strings.Contains(remarks, "no stored settings") != (test.document == nil) {
					t.Errorf("the remarks are %s", remarks)
				}
			}
			if w.count("SELECT count(*) FROM settings WHERE alerts_enabled = $1 AND wake_enabled = $2", test.alerts, test.wake) != 1 {
				t.Errorf("the settings are not alerts %t and waking %t", test.alerts, test.wake)
			}
		})
	}
}

func TestRulesKeepTheirReach(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	for id, document := range map[string]bson.M{
		"everywhere": {"type": "text", "text": " Sale\x00 "},
		"one phone":  {"type": "packageIdentifier", "packageIdentifier": "org.example.noise", "tailscaleId": phone},
		"gone phone": {"type": "text", "text": "x", "tailscaleId": stranger},
		"blank":      {"type": "text", "text": "  "},
		"missing":    {"type": "packageIdentifier", "text": "x"},
		"long":       {"type": "text", "text": strings.Repeat("a", longestPattern+1)},
		"fitting":    {"type": "text", "text": strings.Repeat("ä", longestPattern)},
		"kind":       {"type": "sender", "text": "x"},
	} {
		document["_id"] = id
		w.insert(tsync.BlockRules, document)
	}
	planned, report := w.dry().run(), w.run()
	want := counts{found: 8, imported: 3, skipped: 5}
	if countsOf(planned)[kindRules] != want || countsOf(report)[kindRules] != want {
		t.Fatalf("planned %+v, counted %+v, want %+v", countsOf(planned)[kindRules], countsOf(report)[kindRules], want)
	}
	for id, reason := range map[string]string{
		"gone phone": "not on the tailnet", "blank": "blocks nothing", "missing": "blocks nothing", "long": "would block more", "kind": "no such kind",
	} {
		w.wantSkipped(report, kindRules, id, reason)
	}
	api := coretest.Serve(t, notifications.New(w.fixture.Dependencies), coretest.Caller)
	listed := coretest.Decode[struct {
		Items []notifications.NotificationRule `json:"items"`
	}](t, api.Get("/notification-rules").Body.Bytes())
	reach := map[string]string{}
	for _, rule := range listed.Items {
		reach[rule.Kind+" "+rule.Pattern] = rule.DeviceID
	}
	if device, found := reach["text Sale"]; !found || device != "" {
		t.Errorf("the rule for every device became %v", reach)
	}
	if reach["app org.example.noise"] != phoneID {
		t.Errorf("the rule for one phone became %v", reach)
	}
}
