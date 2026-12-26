package adb

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestRunReturnsWhatTheNodeSays(t *testing.T) {
	t.Parallel()
	node := listing(inState("device"))
	var got nodelink.ADBRun
	node.run = func(_ context.Context, request nodelink.ADBRun) (nodelink.ADBResult, error) {
		got = request
		return nodelink.ADBResult{Output: "hello", Truncated: true}, nil
	}
	api, fixture, _ := serve(t, map[string]*fakeNode{"server": node}, phone)
	arguments := []string{"shell", "echo", "it's a secret"}
	response := api.Post("/devices/phone/adb/commands", map[string]any{"arguments": arguments})
	coretest.WantStatus(t, response.Code, http.StatusOK)
	want := ADBResult{NodeID: "server", Output: "hello", Truncated: true}
	if result := coretest.Decode[ADBResult](t, response.Body.Bytes()); result != want {
		t.Fatalf("result = %+v, want %+v", result, want)
	}
	if got.Serial != phoneSerial || !slices.Equal(got.Arguments, arguments) || got.Input != "" {
		t.Fatalf("the node was asked to run %+v", got)
	}
	wantAudit(t, fixture, "adb.run.shell", core.Succeeded)
}

func TestRunReportsAFailedCommand(t *testing.T) {
	t.Parallel()
	node := listing(inState("device"))
	node.run = func(context.Context, nodelink.ADBRun) (nodelink.ADBResult, error) {
		return nodelink.ADBResult{ExitCode: 1, Output: "no such package"}, nil
	}
	api, fixture, _ := serve(t, map[string]*fakeNode{"server": node}, phone)
	response := api.Post("/devices/phone/adb/commands", map[string]any{"arguments": []string{"uninstall", "com.example.app"}})
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if result := coretest.Decode[ADBResult](t, response.Body.Bytes()); result.ExitCode != 1 || result.Output != "no such package" {
		t.Fatalf("result = %+v", result)
	}
	wantAudit(t, fixture, "adb.run.uninstall", core.Failed)
	fixture.Security.WantNoted(t, core.SecurityEvent{Kind: core.PhoneControlled, DeviceID: phone.ID, OtherDeviceID: coretest.Caller.DeviceID})
}

func TestRunRefusesCommandsForTheNode(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		arguments []string
		action    string
	}{
		{[]string{"kill-server"}, "adb.run.kill-server"},
		{[]string{"push", "/etc/hosts", "/sdcard/private-name"}, "adb.run.push"},
		{[]string{"-s", "private-name", "shell"}, "adb.run"},
		{[]string{"private-name"}, "adb.run"},
		{[]string{"wait-for-device", "kill-server"}, "adb.run.wait-for-device"},
		{[]string{"shell", "private-name\x00"}, "adb.run.shell"},
		{nil, "adb.run"},
	} {
		api, fixture, nodes := serve(t, map[string]*fakeNode{"server": listing(inState("device"))}, phone)
		response := api.Post("/devices/phone/adb/commands", map[string]any{"arguments": test.arguments})
		coretest.WantStatus(t, response.Code, http.StatusUnprocessableEntity)
		if strings.Contains(response.Body.String(), "private-name") {
			t.Errorf("%q: the refusal repeats an argument: %s", test.arguments, response.Body)
		}
		if calls := nodes.calls(); len(calls) != 0 {
			t.Errorf("%q reached the node: %q", test.arguments, calls)
		}
		wantAudit(t, fixture, test.action, core.Refused)
		fixture.Security.WantNoted(t)
	}
}

func TestRunShowsWhatWasPrintedUntilTheTimeout(t *testing.T) {
	t.Parallel()
	node := listing(inState("device"))
	node.run = func(_ context.Context, request nodelink.ADBRun) (nodelink.ADBResult, error) {
		if limit := time.Duration(request.TimeoutMS) * time.Millisecond; limit != commandTimeout {
			t.Errorf("the node stops after %s, want %s", limit, commandTimeout)
		}
		return nodelink.ADBResult{ExitCode: -1, Output: "first line\n", TimedOut: true}, nil
	}
	api, fixture, _ := serve(t, map[string]*fakeNode{"server": node}, phone)
	response := api.Post("/devices/phone/adb/commands", map[string]any{"arguments": []string{"logcat"}})
	coretest.WantStatus(t, response.Code, http.StatusOK)
	want := ADBResult{NodeID: "server", ExitCode: -1, Output: "first line\n", TimedOut: true}
	if result := coretest.Decode[ADBResult](t, response.Body.Bytes()); result != want {
		t.Fatalf("result = %+v, want %+v", result, want)
	}
	wantAudit(t, fixture, "adb.run.logcat", core.Failed)
}

func TestANodeThatNeverAnswersIsGivenUp(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		node := listing(inState("device"))
		node.run = func(ctx context.Context, _ nodelink.ADBRun) (nodelink.ADBResult, error) {
			return nodelink.ADBResult{}, hang(ctx)
		}
		api, fixture, _ := serve(t, map[string]*fakeNode{"server": node}, phone)
		started := time.Now()
		response := api.Post("/devices/phone/adb/commands", map[string]any{"arguments": []string{"logcat"}})
		coretest.WantStatus(t, response.Code, http.StatusGatewayTimeout)
		if elapsed := time.Since(started); elapsed != commandTimeout+hubGrace {
			t.Errorf("gave up after %s, want %s", elapsed, commandTimeout+hubGrace)
		}
		wantAudit(t, fixture, "adb.run.logcat", core.Failed)
	})
}

func TestRunIsCancelledWithItsCallerAndStillAudited(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		node := listing(inState("device"))
		cancelled := false
		node.run = func(ctx context.Context, _ nodelink.ADBRun) (nodelink.ADBResult, error) {
			err := hang(ctx)
			cancelled = true
			return nodelink.ADBResult{}, err
		}
		service, fixture, _ := newService(map[string]*fakeNode{"server": node}, phone)
		audit := &strictAudit{Audit: fixture.Audit}
		service.dependencies.Audit = audit
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		input := &RunADBInput{PathInput: PathInput{DeviceID: phone.ID}}
		input.Body.Arguments = []string{"logcat"}
		if _, err := service.run(ctx, input); err == nil || !cancelled {
			t.Fatalf("error = %v, cancelled = %v", err, cancelled)
		}
		wantAudit(t, fixture, "adb.run.logcat", core.Failed)
	})
}

type strictAudit struct {
	core.Audit
}

func (s *strictAudit) Record(ctx context.Context, action, target string, outcome core.Outcome) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return s.Audit.Record(ctx, action, target, outcome)
}

func TestANodeThatLeavesFailsTheCommand(t *testing.T) {
	t.Parallel()
	node := listing(inState("device"))
	node.run = func(context.Context, nodelink.ADBRun) (nodelink.ADBResult, error) {
		return nodelink.ADBResult{}, nodelink.ErrDisconnected
	}
	api, fixture, nodes := serve(t, map[string]*fakeNode{"server": node}, phone)
	response := api.Post("/devices/phone/adb/commands", map[string]any{"arguments": []string{"reboot"}})
	coretest.WantStatus(t, response.Code, http.StatusServiceUnavailable)
	if calls := nodes.calls(); len(calls) != 1 {
		t.Fatalf("calls = %q, a command must not run twice", calls)
	}
	wantAudit(t, fixture, "adb.run.reboot", core.Failed)
}
