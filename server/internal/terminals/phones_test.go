//go:build darwin || linux

package terminals

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/coder/websocket"
	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/adb"
	"github.com/xicko/tsynapse/server/internal/node/adb/adbtest"
	"github.com/xicko/tsynapse/server/internal/node/terminal"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	phoneID     = "phone"
	phoneSerial = "100.64.0.7:5555"
)

type phoneOwner struct {
	*computer
	phone *adbtest.Phone
}

func newPhoneOwner(t *testing.T) *phoneOwner {
	t.Helper()
	built := newComputer(t, "exec /bin/sh")
	phone := adbtest.New(t)
	phone.List(phoneSerial + " device")
	logger := slog.New(slog.DiscardHandler)
	executor := adb.New(config.Node{ADBPath: phone.Path}, logger)
	executor.ShowLiveIn(terminal.ForPhones(logger, executor.LiveView))
	t.Cleanup(executor.Close)
	built.fixture.Phones.Ready = core.LivePhone{NodeID: nodeID, Serial: phoneSerial}
	owner := &phoneOwner{computer: built, phone: phone}
	owner.phones = executor
	owner.unlink()
	owner.link()
	return owner
}

func (p *phoneOwner) show(arguments ...string) Terminal {
	p.t.Helper()
	answer := p.request(me, http.MethodPost, "/terminals", map[string]any{"deviceId": phoneID, "arguments": arguments}, http.StatusCreated)
	return coretest.Decode[Terminal](p.t, answer)
}

func (p *phoneOwner) updateWaitsFor() string {
	return p.phones.Holds()
}

func (p *phoneOwner) logcat() int {
	p.t.Helper()
	process := 0
	until.True(p.t, "logcat runs", func() bool {
		process, _ = strconv.Atoi(strings.TrimSpace(p.phone.Read("logcat")))
		return process > 0
	})
	return process
}

func TestAPhoneIsShownLiveUntilItIsClosed(t *testing.T) {
	t.Parallel()
	owner := newPhoneOwner(t)
	shown := owner.show("logcat")
	if shown.DeviceID != phoneID || shown.NodeID != nodeID {
		t.Fatalf("opened %+v", shown)
	}
	process := owner.logcat()
	client := owner.join(shown.ID)
	client.waitFor("line 5.")
	until.True(t, "the hub knows what runs", func() bool { return owner.only().Running == "logcat" })
	if owner.updateWaitsFor() == "" {
		t.Fatal("an update of the computer would end the live view")
	}

	owner.unlink()
	owner.link()
	client.waitFor("line 40.")
	if !isRunning(process) {
		t.Fatal("the lost link ended the live view")
	}

	owner.restartHub(func() {})
	owner.link()
	client = owner.join(shown.ID)
	client.waitFor("line 60.")
	if listed := owner.only(); listed.DeviceID != phoneID || listed.ID != shown.ID {
		t.Fatalf("after a restart of the hub, %+v is listed", listed)
	}

	owner.request(me, http.MethodDelete, "/terminals/"+shown.ID, nil, http.StatusNoContent)
	until.True(t, "logcat ended", func() bool { return !isRunning(process) })
	until.True(t, "an update may go on", func() bool { return owner.updateWaitsFor() == "" })
	owner.wantNoRows()
	owner.wantAudit(
		coretest.AuditEntry{Action: "adb.live.logcat", Target: phoneID, Outcome: core.Succeeded},
		coretest.AuditEntry{Action: "adb.live.close", Target: phoneID, Outcome: core.Succeeded},
	)
	owner.fixture.Security.WantNoted(t, core.SecurityEvent{Kind: core.PhoneControlled, DeviceID: phoneID, OtherDeviceID: owner.device})
}

func TestTheShellOfAPhoneTakesInput(t *testing.T) {
	t.Parallel()
	owner := newPhoneOwner(t)
	client := owner.join(owner.show().ID)
	client.send(websocket.MessageBinary, "echo answer-$((40 + 2))\n")
	client.waitFor("answer-42")
	client.send(websocket.MessageText, `{"columns":132,"rows":43}`)
	client.send(websocket.MessageBinary, "stty size\n")
	client.waitFor("43 132")
	client.send(websocket.MessageBinary, "exit 3\n")
	client.wantExit(3)
}

func TestTakingBackOneUseEndsOnlyWhatNeedsIt(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		used       []nodelink.Capability
		phoneStays bool
	}{
		"ADB":       {[]nodelink.Capability{nodelink.CapabilityTerminal}, false},
		"terminals": {[]nodelink.Capability{nodelink.CapabilityADB}, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			owner := newPhoneOwner(t)
			phone, shell := owner.show("logcat"), owner.openShell()
			owner.service.NodeChanged(t.Context(), nodeID, test.used)
			want := shell
			if test.phoneStays {
				want = phone.ID
			}
			until.True(t, "one of both ended", func() bool {
				listed := owner.list(me)
				return len(listed) == 1 && listed[0] == want
			})
		})
	}
}

func TestAnOlderNodeCannotShowAPhone(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.fixture.Phones.Ready = core.LivePhone{NodeID: nodeID, Serial: phoneSerial}
	answer := rig.request(me, http.MethodPost, "/terminals", map[string]any{"deviceId": phoneID}, http.StatusServiceUnavailable)
	if problem := coretest.Decode[huma.ErrorModel](t, answer); problem.Type != "urn:tsynapse:adb:older-node" {
		t.Fatalf("problem = %+v", problem)
	}
}

func TestATerminalIsEitherOnAComputerOrOnAPhone(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	for name, body := range map[string]map[string]any{
		"neither":                 {},
		"both":                    {"nodeId": nodeID, "deviceId": phoneID},
		"arguments on a computer": {"nodeId": nodeID, "arguments": []string{"logcat"}},
		"a folder on a phone":     {"deviceId": phoneID, "directory": "/sdcard"},
	} {
		status, _, answer, err := rig.call(t.Context(), me, http.MethodPost, "/terminals", body)
		if err != nil || status != http.StatusUnprocessableEntity {
			t.Errorf("%s = %d %s, %v", name, status, answer, err)
		}
	}
}

func TestAPhoneThatIsNotReadyOpensNothing(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.fixture.Phones.Err = core.Problem(http.StatusConflict, "adb:not-allowed", "accept the prompt")
	rig.request(me, http.MethodPost, "/terminals", map[string]any{"deviceId": phoneID}, http.StatusConflict)
	if listed := rig.list(me); len(listed) != 0 {
		t.Fatalf("listed = %q", listed)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	select {
	case <-rig.shells:
		t.Fatal("the node was asked")
	case <-ctx.Done():
	}
}
