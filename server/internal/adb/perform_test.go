package adb

import (
	"context"
	"net/http"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestACommandThatNeverArrivedIsSentAgainOnce(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		output string
		after  string
		runs   int
	}{
		"the phone was offline":           {"adb: device offline\n", stateOffline, 2},
		"the phone was gone":              {"error: device '" + phoneSerial + "' not found\n", "", 2},
		"on Windows":                      {"adb.exe: device '" + phoneSerial + "' not found\r\n", "", 2},
		"adb had to start":                {"* daemon not running; starting now at tcp:5037\n* daemon started successfully\nadb: device offline", stateOffline, 2},
		"the phone is still connected":    {"adb: device offline\n", stateReady, 1},
		"the command printed more":        {"rebooting\nadb: device offline\n", stateOffline, 1},
		"the connection broke in between": {"error: closed\n", stateOffline, 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			node := listing(inState(stateReady)).connectsAs(stateReady)
			runs := 0
			node.run = func(context.Context, nodelink.ADBRun) (nodelink.ADBResult, error) {
				runs++
				if runs > 1 {
					return nodelink.ADBResult{Output: "ok"}, nil
				}
				node.devices = nil
				if test.after != "" {
					node.devices = []nodelink.ADBDevice{inState(test.after)}
				}
				return nodelink.ADBResult{ExitCode: 1, Output: test.output}, nil
			}
			api, _, _ := serve(t, map[string]*fakeNode{"a": node}, phone)
			response := api.Post("/devices/phone/adb/commands", map[string]any{"arguments": []string{"reboot"}})
			coretest.WantStatus(t, response.Code, http.StatusOK)
			if runs != test.runs {
				t.Fatalf("the command ran %d times, want %d", runs, test.runs)
			}
		})
	}
}

func TestAPhoneThatLeavesDuringASilentCommandIsOffline(t *testing.T) {
	t.Parallel()
	for name, answer := range map[string]struct {
		result nodelink.ADBResult
		err    error
		leaves bool
		status int
		kind   string
	}{
		"and left":                      {result: nodelink.ADBResult{ExitCode: -1, TimedOut: true}, leaves: true, status: http.StatusServiceUnavailable, kind: offline},
		"and is still here":             {result: nodelink.ADBResult{ExitCode: -1, TimedOut: true}, status: http.StatusOK},
		"on an older node, and left":    {err: nodelink.Errorf(nodelink.CodeUnavailable, "adb did not finish within 30s"), leaves: true, status: http.StatusServiceUnavailable, kind: offline},
		"on an older node, still there": {err: nodelink.Errorf(nodelink.CodeUnavailable, "adb did not finish within 30s"), status: http.StatusGatewayTimeout, kind: olderNode},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			node := listing(inState(stateReady))
			api, fixture, _ := serve(t, map[string]*fakeNode{"a": node}, phone)
			node.run = func(context.Context, nodelink.ADBRun) (nodelink.ADBResult, error) {
				fixture.Devices.Items[0].Online = !answer.leaves
				return answer.result, answer.err
			}
			response := api.Post("/devices/phone/adb/commands", map[string]any{"arguments": []string{"logcat"}})
			coretest.WantStatus(t, response.Code, answer.status)
			if answer.kind != "" {
				wantProblem(t, response, answer.kind)
			}
		})
	}
}
