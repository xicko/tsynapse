package hub

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/nodes"
)

const (
	pin         = "24682468"
	phoneSerial = "100.64.0.7:5555"
)

type phoneExecutor struct {
	delay time.Duration
	asked chan string
}

func (e phoneExecutor) Capability() nodelink.Capability              { return nodelink.CapabilityADB }
func (e phoneExecutor) Available(context.Context) error              { return nil }
func (e phoneExecutor) Run(ctx context.Context, _ node.Caller) error { <-ctx.Done(); return nil }

func (e phoneExecutor) Handlers(node.Caller) map[string]nodelink.Handler {
	phone := nodelink.ADBDevice{Serial: phoneSerial, State: "device"}
	answer := func(value any) nodelink.Handler {
		return func(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			e.asked <- string(body)
			time.Sleep(e.delay)
			return value, nil
		}
	}
	return map[string]nodelink.Handler{
		nodelink.MethodADBDevices: answer(nodelink.ADBDevices{Devices: []nodelink.ADBDevice{phone}}),
		nodelink.MethodADBConnect: answer(phone),
		nodelink.MethodADBRun:     answer(nodelink.ADBResult{}),
	}
}

func (e phoneExecutor) requests() string {
	var requests []string
	for len(e.asked) > 0 {
		requests = append(requests, <-e.asked)
	}
	return strings.Join(requests, "\n")
}

func TestAPINReachesOnlyATrustedNode(t *testing.T) {
	t.Parallel()
	home := identity.Caller{Login: "me@example.com", DeviceID: "nHOME1CNTRL", DeviceName: "home.example.ts.net"}
	taken := identity.Caller{Login: "me@example.com", DeviceID: "nTAKEN2CNTRL", DeviceName: "taken.example.ts.net"}
	for name, test := range map[string]struct {
		trusted   string
		status    int
		receivers []string
	}{
		"nobody is trusted":           {"", http.StatusServiceUnavailable, nil},
		"trusted by id":               {"adb:" + home.DeviceID, http.StatusNoContent, []string{home.DeviceID}},
		"trusted by name":             {"adb:" + home.DeviceName, http.StatusNoContent, []string{home.DeviceID}},
		"the other one is trusted":    {"adb:" + taken.DeviceID, http.StatusNoContent, []string{taken.DeviceID}},
		"trusted with something else": {"terminal:" + taken.DeviceID + ",agent:" + home.DeviceID, http.StatusServiceUnavailable, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			settings := config.Hub{Environment: config.Production}
			if test.trusted != "" {
				if err := settings.TrustedNodes.UnmarshalText([]byte(test.trusted)); err != nil {
					t.Fatal(err)
				}
			}
			tailnet := newTailnet(t, settings)
			phones := map[string]phoneExecutor{
				home.DeviceID:  {delay: 100 * time.Millisecond, asked: make(chan string, 32)},
				taken.DeviceID: {asked: make(chan string, 32)},
			}
			tailnet.link(t, home, phones[home.DeviceID])
			tailnet.link(t, taken, phones[taken.DeviceID])

			status := tailnet.post(t, home, "/devices/phone/adb/unlock", `{"pin":"`+pin+`"}`)
			coretest.WantStatus(t, status, test.status)
			for nodeID, phone := range phones {
				requests := phone.requests()
				if slices.Contains(test.receivers, nodeID) {
					if !strings.Contains(requests, pin) {
						t.Errorf("%s did not get the PIN: %s", nodeID, requests)
					}
				} else if requests != "" {
					t.Errorf("%s was asked for %s", nodeID, requests)
				}
			}
		})
	}
}

func TestAPINFollowsWhatThePhoneAllows(t *testing.T) {
	t.Parallel()
	home := identity.Caller{Login: "me@example.com", DeviceID: "nHOME1CNTRL", DeviceName: "home.example.ts.net"}
	owner := identity.Caller{Login: "me@example.com", DeviceID: "phone", DeviceName: "phone.example.ts.net"}
	tailnet := newTailnet(t, config.Hub{Environment: config.Production})
	phone := phoneExecutor{asked: make(chan string, 32)}
	tailnet.link(t, home, phone)
	trust := "/nodes/" + home.DeviceID + "/trust/adb"
	for _, step := range []struct {
		caller       identity.Caller
		method, path string
		want         int
		arrives      bool
	}{
		{home, http.MethodPut, trust, http.StatusForbidden, false},
		{owner, http.MethodPost, "/devices/phone/adb/unlock", http.StatusServiceUnavailable, false},
		{owner, http.MethodPut, trust, http.StatusNoContent, false},
		{owner, http.MethodPost, "/devices/phone/adb/unlock", http.StatusNoContent, true},
		{owner, http.MethodDelete, trust, http.StatusNoContent, false},
		{owner, http.MethodPost, "/devices/phone/adb/unlock", http.StatusServiceUnavailable, false},
	} {
		phone.requests()
		coretest.WantStatus(t, tailnet.send(t, step.caller, step.method, step.path, `{"pin":"`+pin+`"}`), step.want)
		if arrived := strings.Contains(phone.requests(), pin); arrived != step.arrives {
			t.Fatalf("after %s %s the PIN arrived: %t", step.method, step.path, arrived)
		}
	}
}

func TestTheDevelopmentNodeSuggestsAnEntryThatWorks(t *testing.T) {
	t.Parallel()
	withheld := developmentNode(t, "terminal:nOTHER9CNTRL").Withheld
	if len(withheld) != 1 {
		t.Fatalf("withheld %+v, want adb", withheld)
	}
	reason := withheld[0].Reason
	suggested := reason[strings.LastIndex(reason, " ")+1:]
	if used := developmentNode(t, suggested).Capabilities; !slices.Contains(used, "adb") {
		t.Fatalf("%q did not help, the node is used for %v", suggested, used)
	}
}

func developmentNode(t *testing.T, trusted string) nodes.Node {
	t.Helper()
	settings := config.Hub{Environment: config.Development}
	if err := settings.TrustedNodes.UnmarshalText([]byte(trusted)); err != nil {
		t.Fatal(err)
	}
	handler, _, err := New(settings, databasetest.New(t), slog.New(slog.DiscardHandler)).Handler(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	startNode(t, handler, phoneExecutor{})
	return waitForNode(t, handler, true)
}

type tailnet struct {
	hub *Hub
}

func newTailnet(t *testing.T, settings config.Hub) tailnet {
	t.Helper()
	pool := databasetest.New(t)
	for _, statement := range []string{
		"INSERT INTO devices (id, name, hostname, os, addresses, online) VALUES ('phone', 'phone.example.ts.net', 'phone', 'android', '{100.64.0.7}', true)",
		"INSERT INTO device_configs (device_id, adb_port) VALUES ('phone', 5555)",
	} {
		if _, err := pool.Exec(t.Context(), statement); err != nil {
			t.Fatal(err)
		}
	}
	return tailnet{hub: New(settings, pool, slog.New(slog.DiscardHandler))}
}

func (n tailnet) handlerFor(caller identity.Caller) http.Handler {
	handler, _ := httpx.NewRouter(httpx.Options{
		Version:      "test",
		Logger:       slog.New(slog.DiscardHandler),
		Resolver:     identity.Fixed{Caller: caller},
		Policy:       identity.Policy{Logins: []string{caller.Login}},
		AllowedHosts: []string{"127.0.0.1"},
		Modules:      n.hub.modules,
	})
	return handler
}

func (n tailnet) link(t *testing.T, caller identity.Caller, executor node.Executor) {
	t.Helper()
	startNode(t, n.handlerFor(caller), executor)
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if n.lists(t, caller) {
			return
		}
	}
	t.Fatalf("%s never linked", caller.DeviceName)
}

func startNode(t *testing.T, handler http.Handler, executor node.Executor) (stop func()) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	settings := config.Node{HubURL: server.URL, Capabilities: []string{string(executor.Capability())}}
	linked, err := node.New(t.Context(), settings, []node.Executor{executor}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	ctx, unlink := context.WithCancel(t.Context())
	finished := make(chan error, 1)
	go func() { finished <- linked.Run(ctx) }()
	stop = sync.OnceFunc(func() {
		unlink()
		if err := <-finished; err != nil {
			t.Error(err)
		}
	})
	t.Cleanup(stop)
	return stop
}

func (n tailnet) lists(t *testing.T, caller identity.Caller) bool {
	t.Helper()
	recorder := httptest.NewRecorder()
	n.handlerFor(caller).ServeHTTP(recorder, requestTo(t, http.MethodGet, "/nodes", ""))
	for _, listed := range coretest.Decode[nodes.NodeList](t, recorder.Body.Bytes()).Items {
		if listed.ID == caller.DeviceID {
			return listed.Connected
		}
	}
	return false
}

func (n tailnet) post(t *testing.T, caller identity.Caller, path, body string) int {
	t.Helper()
	return n.send(t, caller, http.MethodPost, path, body)
}

func (n tailnet) send(t *testing.T, caller identity.Caller, method, path, body string) int {
	t.Helper()
	recorder := httptest.NewRecorder()
	n.handlerFor(caller).ServeHTTP(recorder, requestTo(t, method, path, body))
	return recorder.Code
}

func requestTo(t *testing.T, method, path, body string) *http.Request {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), method, httpx.BasePath+path, strings.NewReader(body))
	request.Host = "127.0.0.1"
	request.Header.Set("Content-Type", "application/json")
	return request
}
