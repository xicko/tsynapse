//go:build unix

package adb

import (
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func withApps(t *testing.T) *phoneTest {
	t.Helper()
	test := servePhone(t, "")
	test.phone.Install(
		[]string{
			"4 activities found:",
			"  Activity #0:",
			"    priority=0 preferredOrder=0 match=0x108000 specificIndex=-1 isDefault=false",
			"    com.example.mail/com.example.mail.ui.Main",
			"  Activity #1:",
			"    priority=0 preferredOrder=0 match=0x108000 specificIndex=-1 isDefault=false",
			"    com.example.settings/.Settings",
			"    com.example.maps/.Maps",
			"    com.example.maps/.Second",
		},
		[]string{"package:com.example.mail", "package:com.example.maps", "package:com.example.keyboard", "package:strange;name"},
		[]string{
			"  In-memory daily stats",
			`      package=com.example.maps totalTimeUsed="15:20" lastTimeUsed="2026-12-20 10:00:00" totalTimeVisible="15:21" lastTimeVisible="2026-12-20 10:00:01"`,
			`      package=com.example.settings totalTimeUsed="00:20" lastTimeUsed="2026-12-22 09:00:00"`,
			`      package=com.example.keyboard totalTimeUsed="00:00" lastTimeUsed="1970-01-01 01:00:00"`,
			"  In-memory yearly stats",
			`      package=com.example.maps totalTimeUsed="99:20" lastTimeUsed="2026-12-19 10:00:00"`,
		},
	)
	return test
}

func TestTheAppsOfAPhoneAreListedByTheirLastUse(t *testing.T) {
	t.Parallel()
	test := withApps(t)
	test.fixture.AppNames["com.example.mail"] = "Mail"
	test.fixture.AppNames["com.example.keyboard"] = "Keys"
	response := test.Get("/devices/phone/apps")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	want := []DeviceApp{
		{Package: "com.example.settings", System: true},
		{Package: "com.example.maps"},
		{Package: "com.example.keyboard", Name: "Keys"},
		{Package: "com.example.mail", Name: "Mail"},
	}
	if got := coretest.Decode[DeviceAppList](t, response.Body.Bytes()).Items; !slices.Equal(got, want) {
		t.Fatalf("apps = %+v, want %+v", got, want)
	}
}

func TestAPhoneWithoutAListOfAppsIsAnError(t *testing.T) {
	t.Parallel()
	test := servePhone(t, "")
	coretest.WantStatus(t, test.Get("/devices/phone/apps").Code, http.StatusBadGateway)
}

func TestWhatCanBeDoneWithAnApp(t *testing.T) {
	t.Parallel()
	const mail = "com.example.mail"
	for name, test := range map[string]struct {
		app       string
		action    string
		uninstall string
		fails     bool
		status    int
		started   []string
	}{
		"open":                {app: mail, action: "open", status: http.StatusNoContent, started: []string{"am start -n com.example.mail/com.example.mail.ui.Main"}},
		"stop":                {app: mail, action: "stop", status: http.StatusNoContent, started: []string{"am force-stop com.example.mail"}},
		"info":                {app: mail, action: "info", status: http.StatusNoContent, started: []string{"am start -a android.settings.APPLICATION_DETAILS_SETTINGS -d package:com.example.mail"}},
		"uninstall":           {app: mail, action: "uninstall", uninstall: "Success", status: http.StatusNoContent, started: []string{"pm uninstall com.example.mail"}},
		"uninstall refused":   {app: mail, action: "uninstall", uninstall: "Failure [DELETE_FAILED_DEVICE_POLICY_MANAGER]", status: http.StatusBadGateway, started: []string{"pm uninstall com.example.mail"}},
		"it does not start":   {app: mail, action: "open", fails: true, status: http.StatusBadGateway, started: []string{"am start -n com.example.mail/com.example.mail.ui.Main"}},
		"nothing to open":     {app: "com.example.keyboard", action: "open", status: http.StatusConflict},
		"it is gone":          {app: "com.example.gone", action: "uninstall", status: http.StatusNotFound},
		"a name with a shell": {app: "com.example;reboot", action: "stop", status: http.StatusUnprocessableEntity},
		"a name with a line":  {app: "com.example%0Areboot", action: "stop", status: http.StatusUnprocessableEntity},
		"an unknown action":   {app: mail, action: "clear", status: http.StatusUnprocessableEntity},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			served := withApps(t)
			served.phone.AnswerUninstall(test.uninstall)
			if test.fails {
				served.phone.FailStart()
			}
			response := served.Post("/devices/phone/apps/"+test.app+"/actions", map[string]any{"action": test.action})
			coretest.WantStatus(t, response.Code, test.status)
			if got := served.phone.Started(); !slices.Equal(got, test.started) {
				t.Fatalf("the phone was told %q, want %q", got, test.started)
			}
			switch test.status {
			case http.StatusUnprocessableEntity:
				if calls := served.phone.Calls(); len(calls) != 0 {
					t.Fatalf("adb ran %q", calls)
				}
			case http.StatusNoContent:
				wantAudit(t, served.fixture, "adb.app."+test.action, core.Succeeded)
			default:
				wantAudit(t, served.fixture, "adb.app."+test.action, core.Failed)
			}
		})
	}
}
