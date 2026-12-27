package hub

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/devices"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type sleepyExecutor struct {
	asked chan nodelink.PowerChange
}

func (e sleepyExecutor) Capability() nodelink.Capability { return nodelink.CapabilityPower }
func (e sleepyExecutor) Available(context.Context) error { return nil }

func (e sleepyExecutor) Run(ctx context.Context, hub node.Caller) error {
	offer := nodelink.PowerOffer{
		Actions: []nodelink.PowerAction{nodelink.PowerSleep},
		Missing: []nodelink.MissingPower{{Action: nodelink.PowerRestart, Reason: "it never restarts"}},
	}
	return hub.Call(ctx, nodelink.MethodPowerOffer, offer, nil)
}

func (e sleepyExecutor) Handlers(node.Caller) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodPowerChange: func(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			var change nodelink.PowerChange
			if err := json.Unmarshal(body, &change); err != nil {
				return nil, err
			}
			e.asked <- change
			return struct{}{}, nil
		},
	}
}

func (n tailnet) followDevices(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	for _, module := range n.hub.modules {
		if service, found := module.(*devices.Service); found {
			go func() {
				defer close(finished)
				_ = service.Run(ctx)
			}()
		}
	}
	t.Cleanup(func() {
		cancel()
		until.Received(t, finished)
	})
}

func TestAPhonePutsAComputerToSleepThroughItsLink(t *testing.T) {
	t.Parallel()
	joined := newTailnet(t, config.Hub{Environment: config.Production, TailscaleSocket: serveTailscale(t, laptop)})
	if _, err := joined.hub.database.Exec(t.Context(),
		"INSERT INTO devices (id, name, hostname, os, addresses, online) VALUES ($1, $2, $2, 'windows', '{100.64.0.8}', true)", desk.DeviceID, desk.DeviceName); err != nil {
		t.Fatal(err)
	}
	joined.followDevices(t)
	seen := func() devices.Device {
		recorder := httptest.NewRecorder()
		joined.handlerFor(owner).ServeHTTP(recorder, requestTo(t, http.MethodGet, "/devices/"+desk.DeviceID, ""))
		coretest.WantStatus(t, recorder.Code, http.StatusOK)
		return coretest.Decode[devices.Device](t, recorder.Body.Bytes())
	}
	path := "/devices/" + desk.DeviceID + "/power"
	coretest.WantStatus(t, joined.post(t, owner, path, `{"action":"sleep"}`), http.StatusServiceUnavailable)

	executor := sleepyExecutor{asked: make(chan nodelink.PowerChange, 4)}
	unlink := startNode(t, joined.handlerFor(desk), executor)
	until.True(t, "the computer says what it can do", func() bool { return seen().Power != nil })
	if power := seen().Power; !slices.Equal(power.Actions, []nodelink.PowerAction{nodelink.PowerSleep}) || len(power.Missing) != 1 || power.Missing[0].Reason != "it never restarts" {
		t.Fatalf("the phone sees %+v", power)
	}

	coretest.WantStatus(t, joined.post(t, owner, path, `{"action":"sleep"}`), http.StatusAccepted)
	coretest.WantStatus(t, joined.post(t, owner, path, `{"action":"sleep"}`), http.StatusAccepted)
	if change := until.Received(t, executor.asked); change != (nodelink.PowerChange{Action: nodelink.PowerSleep}) || len(executor.asked) != 0 {
		t.Fatalf("the computer was asked for %+v and %d more", change, len(executor.asked))
	}
	if change := seen().PowerChange; change == nil || change.State != "leaving" || !seen().Online {
		t.Fatalf("the phone sees %+v before the computer has left", change)
	}

	unlink()
	until.True(t, "the computer is gone", func() bool {
		device := seen()
		return device.PowerChange != nil && device.PowerChange.State == "gone" && !device.Online
	})
	startNode(t, joined.handlerFor(desk), executor)
	until.True(t, "the computer is back", func() bool {
		device := seen()
		return device.PowerChange == nil && device.Power != nil && device.Online
	})

	var who string
	if err := joined.hub.database.QueryRow(t.Context(),
		"SELECT string_agg(actor_login || ' ' || outcome, ', ' ORDER BY id) FROM audit_entries WHERE action = 'device.power.sleep'").Scan(&who); err != nil {
		t.Fatal(err)
	}
	if want := owner.Login + " failed, " + owner.Login + " succeeded, " + owner.Login + " succeeded"; who != want {
		t.Fatalf("the audit log has %q, want %q", who, want)
	}
}
