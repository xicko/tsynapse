package push

import (
	"net/http"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestATestMessageGoesOnlyToTheCaller(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.useNtfy()
	running.register(t, map[string]string{coretest.Caller.DeviceID: "mine", "n2": "other"})
	api := coretest.Serve(t, running.Service, coretest.Caller)
	path := "/devices/" + coretest.Caller.DeviceID + "/push-tests"

	coretest.WantStatus(t, api.Post(path).Code, http.StatusServiceUnavailable)
	running.start(t)
	until.True(t, "the hub is ready", func() bool { return running.Service.fcm.Load() != nil })
	coretest.WantStatus(t, api.Post(path).Code, http.StatusNoContent)
	coretest.WantStatus(t, api.Post("/devices/n2/push-tests").Code, http.StatusForbidden)
	running.finish(t)

	wantTokens(t, running.fcm.tokens(), "mine")
	if sent := running.fcm.sent()[0]; sent.Data[categoryKey] != string(core.CategoryTest) || sent.Android.Priority != "HIGH" {
		t.Fatalf("sent %+v", sent)
	}
	if len(running.ntfy.received) != 0 {
		t.Fatalf("ntfy got %+v", running.ntfy.received)
	}
}

func TestAFailedTestSaysWhatToDo(t *testing.T) {
	t.Parallel()
	for name, wanted := range map[string]struct {
		answer reply
		status int
		says   string
	}{
		"an expired address":  {refusal(http.StatusNotFound, fcmUnregistered), http.StatusConflict, "no longer knows this device"},
		"another project":     {refusal(http.StatusForbidden, fcmOtherProject), http.StatusConflict, "different Firebase projects"},
		"a refused key":       {refusal(http.StatusForbidden, ""), http.StatusConflict, "Make a new key"},
		"too many messages":   {refusal(http.StatusTooManyRequests, "QUOTA_EXCEEDED"), http.StatusServiceUnavailable, "in a minute"},
		"an outage":           {refusal(http.StatusServiceUnavailable, "UNAVAILABLE"), http.StatusServiceUnavailable, "does not reach Firebase"},
		"something not known": {refusal(http.StatusBadRequest, "INVALID_ARGUMENT"), http.StatusBadGateway, "INVALID_ARGUMENT"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			running := newHarness(t)
			running.register(t, map[string]string{coretest.Caller.DeviceID: "mine"})
			running.fcm.answer = func(fcmMessage, int) reply { return wanted.answer }
			running.start(t)
			until.True(t, "the hub is ready", func() bool { return running.Service.fcm.Load() != nil })
			answer := coretest.Serve(t, running.Service, coretest.Caller).Post("/devices/" + coretest.Caller.DeviceID + "/push-tests")
			coretest.WantStatus(t, answer.Code, wanted.status)
			if text := answer.Body.String(); !strings.Contains(text, wanted.says) || strings.Contains(text, "mine") {
				t.Fatalf("the answer is %s", text)
			}
			if count := len(running.fcm.sent()); count != 1 {
				t.Fatalf("tried %d times", count)
			}
			running.finish(t)
		})
	}
}

func TestATestNeedsAKeyAndAnAddress(t *testing.T) {
	t.Parallel()
	path := "/devices/" + coretest.Caller.DeviceID + "/push-tests"
	refused := func(running *harness, says string) {
		t.Helper()
		answer := coretest.Serve(t, running.Service, coretest.Caller).Post(path)
		coretest.WantStatus(t, answer.Code, http.StatusConflict)
		if !strings.Contains(answer.Body.String(), says) {
			t.Fatalf("the answer is %s", answer.Body)
		}
	}
	without := newHarness(t)
	without.dependencies.Config.FCMCredentialsFile = ""
	refused(without, "no Firebase key yet")

	unknown := newHarness(t)
	unknown.start(t)
	until.True(t, "the hub is ready", func() bool { return unknown.Service.fcm.Load() != nil })
	refused(unknown, "does not have the push address")
	unknown.finish(t)
}

func TestATestMessageReachesAnAppThatDrawsItself(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.registerDrawing(t, map[string]string{coretest.Caller.DeviceID: "mine"})
	running.start(t)
	until.True(t, "the hub is ready", func() bool { return running.Service.fcm.Load() != nil })
	answer := coretest.Serve(t, running.Service, coretest.Caller).Post("/devices/" + coretest.Caller.DeviceID + "/push-tests")
	coretest.WantStatus(t, answer.Code, http.StatusNoContent)
	running.finish(t)
	wantTokens(t, running.fcm.tokens(), "mine")
}
