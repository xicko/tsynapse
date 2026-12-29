package adb

import (
	"net/http"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func TestACommandOnAPhoneNeedsThePhone(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		node string
		want int
	}{
		"through another computer": {"server", http.StatusForbidden},
		"through its own computer": {coretest.Caller.DeviceID, http.StatusOK},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api, fixture, nodes := serve(t, map[string]*fakeNode{test.node: listing(inState("device"))}, phone)
			fixture.Consents.Phones = []string{"phone"}
			coretest.WantStatus(t, api.Post("/devices/phone/adb/commands", map[string]any{"arguments": []string{"shell", "input", "tap", "10", "10"}}).Code, test.want)
			asked := fixture.Consents.Asked()
			if wasRun := len(nodes.calls()) > 0; wasRun != (test.want == http.StatusOK) || wasRun == (len(asked) > 0) {
				t.Fatalf("the command ran: %t, the phone is asked %+v", wasRun, asked)
			}
			if len(asked) > 0 && asked[0].Detail != "shell input tap 10 10" {
				t.Fatalf("the phone shows %q", asked[0].Detail)
			}
		})
	}
}
