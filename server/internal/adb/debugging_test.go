package adb

import (
	"strings"
	"testing"
)

func TestAPhoneThatHidesTheSwitchIsNotCalledOffForCertain(t *testing.T) {
	t.Parallel()
	for mayBeOn, detail := range map[bool]string{false: debuggingOffDetail, true: debuggingMovedDetail} {
		device := phone
		device.ADBPort, device.DebuggingIsOff, device.DebuggingMayBeOn = 0, true, mayBeOn
		api, _, _ := serve(t, map[string]*fakeNode{"a": listing()}, device)
		response := api.Post("/devices/phone/adb/connect")
		wantProblem(t, response, debuggingOff)
		if !strings.Contains(response.Body.String(), detail) {
			t.Fatalf("the phone may be on = %t: %s", mayBeOn, response.Body)
		}
	}
}
