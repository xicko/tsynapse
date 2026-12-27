package adb

import (
	"context"
	"net/http"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestACommandIsNotedWhenItsCallerHangsUp(t *testing.T) {
	t.Parallel()
	ctx, hangUp := context.WithCancel(t.Context())
	node := listing(inState("device"))
	node.run = func(ctx context.Context, _ nodelink.ADBRun) (nodelink.ADBResult, error) {
		hangUp()
		<-ctx.Done()
		return nodelink.ADBResult{}, ctx.Err()
	}
	api, fixture, nodes := serve(t, map[string]*fakeNode{"server": node}, phone)
	api.PostCtx(ctx, "/devices/phone/adb/commands", map[string]any{"arguments": []string{"reboot"}})
	if calls := nodes.calls(); len(calls) != 1 {
		t.Fatalf("calls = %q", calls)
	}
	fixture.Security.WantNoted(t, controlled)
	if hands, wasEver := fixture.Devices.Hands("phone"); hands != 0 || !wasEver {
		t.Errorf("%d still control the phone, ever = %v", hands, wasEver)
	}
}

func TestAWrongPINIsNoted(t *testing.T) {
	t.Parallel()
	node := listing(inState("device"))
	node.run = func(context.Context, nodelink.ADBRun) (nodelink.ADBResult, error) {
		return nodelink.ADBResult{ExitCode: exitLocked}, nil
	}
	api, fixture, _ := serve(t, map[string]*fakeNode{"server": node}, phone)
	for _, pin := range []string{"1111", "2222", "3333"} {
		coretest.WantStatus(t, api.Post("/devices/phone/adb/unlock", map[string]any{"pin": pin}).Code, http.StatusConflict)
	}
	fixture.Security.WantNoted(t, controlled, controlled, controlled)
}

func TestAnActionOnAnAppIsNotedWhenItsAnswerIsLost(t *testing.T) {
	t.Parallel()
	node := listing(inState("device"))
	node.run = func(context.Context, nodelink.ADBRun) (nodelink.ADBResult, error) {
		return nodelink.ADBResult{}, nodelink.ErrDisconnected
	}
	api, fixture, _ := serve(t, map[string]*fakeNode{"server": node}, phone)
	coretest.WantStatus(t, api.Post("/devices/phone/apps/com.example.app/actions", map[string]any{"action": "uninstall"}).Code, http.StatusServiceUnavailable)
	fixture.Security.WantNoted(t, controlled)
}

func TestWhatNeverReachesThePhoneIsNotNoted(t *testing.T) {
	t.Parallel()
	node := listing(inState("offline"))
	node.connect = func(context.Context, string) (nodelink.ADBDevice, error) {
		return nodelink.ADBDevice{}, nodelink.Errorf(nodelink.CodeUnavailable, "adb could not connect")
	}
	api, fixture, nodes := serve(t, map[string]*fakeNode{"server": node}, phone)
	if status := api.Post("/devices/phone/adb/commands", map[string]any{"arguments": []string{"reboot"}}).Code; status < http.StatusBadRequest {
		t.Fatalf("the command answered %d, calls = %q", status, nodes.calls())
	}
	fixture.Security.WantNoted(t)
}

var controlled = core.SecurityEvent{Kind: core.PhoneControlled, DeviceID: phone.ID, OtherDeviceID: coretest.Caller.DeviceID}
