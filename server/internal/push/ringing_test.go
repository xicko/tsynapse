package push

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
)

func TestAPhoneRingsUntilItIsStopped(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.useNtfy()
	audit := &coretest.Audit{}
	running.dependencies.Audit = audit
	running.registerDrawing(t, map[string]string{"n1": "phone", "n2": "tablet"})
	running.register(t, map[string]string{"n3": "older app"})
	running.UseDevices(&coretest.Devices{Items: []core.Device{{ID: "n4", Name: "desk", OwnName: "Desk"}}})
	running.start(t)
	desk := coretest.Serve(t, running.Service, identity.Caller{DeviceID: "n4", DeviceName: "desk"})

	coretest.WantStatus(t, desk.Post("/devices/n1/ring", map[string]any{}).Code, http.StatusAccepted)
	until.True(t, "the ringing", func() bool { return len(running.shown()) == 1 })
	one := running.shown()[0]
	life, err := time.ParseDuration(one.Android.TimeToLive)
	if err != nil || life <= 0 || life > ringsFor {
		t.Fatalf("a phone that was offline rings after %q", one.Android.TimeToLive)
	}
	if one.Token != "phone" || one.Android.Priority != "HIGH" || one.Data[ringData] != ringSound || one.Data[endsInKey] == "" || one.Data[titleKey] != "Desk looks for this phone" {
		t.Fatalf("sent %+v", one)
	}
	coretest.WantStatus(t, desk.Delete("/devices/n1/ring").Code, http.StatusNoContent)
	until.True(t, "the end", func() bool { return running.takenBack()["phone"] == "ring:n1" })

	coretest.WantStatus(t, desk.Post("/devices/n2/ring", map[string]any{"silently": true}).Code, http.StatusAccepted)
	until.True(t, "the light", func() bool { return len(running.shown()) == 2 })
	if light := running.shown()[1]; light.Token != "tablet" || light.Data[ringData] != ringLight {
		t.Fatalf("sent %+v", light)
	}
	if err := running.Ring(t.Context(), "n1", wording.AsIs("Someone is at the door")); err != nil {
		t.Fatal(err)
	}
	until.True(t, "the ringing for a rule", func() bool { return len(running.shown()) == 3 })
	if third := running.shown()[2]; third.Token != "phone" || third.Data[ringData] != ringSound || third.Data[titleKey] != "Someone is at the door" {
		t.Fatalf("sent %+v", third)
	}
	for _, deviceID := range []string{"n3", "n4", "unknown"} {
		coretest.WantStatus(t, desk.Post("/devices/"+deviceID+"/ring", map[string]any{}).Code, http.StatusConflict)
	}
	running.finish(t)
	if got := running.ntfy.sent(); len(got) != 0 {
		t.Fatalf("ntfy got %+v", got)
	}
	for _, want := range []coretest.AuditEntry{{Action: ringAction, Target: "n1", Outcome: core.Succeeded}, {Action: ringAction, Target: "n3", Outcome: core.Failed}} {
		if !slices.Contains(audit.Entries(), want) {
			t.Fatalf("the audit log has %+v", audit.Entries())
		}
	}
}
