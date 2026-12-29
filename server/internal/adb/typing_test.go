//go:build unix

package adb

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
	nodeadb "github.com/xicko/tsynapse/server/internal/node/adb"
	"github.com/xicko/tsynapse/server/internal/node/adb/adbtest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type executorNodes struct {
	handlers map[string]nodelink.Handler
	logger   *slog.Logger
}

func (e executorNodes) NodeIDs() []string {
	return []string{"server"}
}

func (e executorNodes) WithCapability(nodelink.Capability) []string {
	return []string{"server"}
}

func (e executorNodes) Open(context.Context, string, string, any) (*nodelink.Stream, error) {
	return nil, errors.New("adb opens no streams")
}

func (e executorNodes) Call(ctx context.Context, _, method string, parameters, result any) error {
	body, err := json.Marshal(parameters)
	if err != nil {
		return err
	}
	answer, err := e.handlers[method](ctx, body, nil)
	if err != nil {
		e.logger.Error("handle a link request", "method", method, "error", err)
		return err
	}
	encoded, err := json.Marshal(answer)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, result)
}

type recordedEvents struct {
	published []string
}

func (r *recordedEvents) Publish(eventType events.Type, data any) {
	r.published = append(r.published, fmt.Sprintf("%s %+v", eventType, data))
}

type phoneTest struct {
	humatest.TestAPI
	service *Service
	phone   *adbtest.Phone
	fixture *coretest.Fixture
	events  *recordedEvents
	logs    *bytes.Buffer
}

func servePhone(t *testing.T, adbPath string) *phoneTest {
	t.Helper()
	fake := adbtest.New(t)
	fake.List(phoneSerial + " device")
	if adbPath == "" {
		adbPath = fake.Path
	}
	test := &phoneTest{phone: fake, fixture: coretest.New(nil), events: &recordedEvents{}, logs: &bytes.Buffer{}}
	logger := slog.New(slog.NewJSONHandler(test.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	executor := nodeadb.New(config.Node{ADBPath: adbPath}, logger)
	t.Cleanup(executor.Close)
	test.fixture.Devices.Items = []core.Device{phone}
	dependencies := test.fixture.Dependencies
	dependencies.Logger = logger
	dependencies.Events = test.events
	dependencies.Nodes = executorNodes{handlers: executor.Handlers(nil), logger: logger}
	service := New(dependencies)
	service.permissions = newPermissions(&rememberedGrants{granted: []string{phone.ID + " " + "server"}})
	test.service = service
	test.TestAPI = coretest.Serve(t, service, coretest.Caller)
	return test
}

func (p *phoneTest) input(t *testing.T, body map[string]any) int {
	t.Helper()
	return p.Post("/devices/phone/adb/input", body).Code
}

func TestTextArrivesOnTheDeviceUnchanged(t *testing.T) {
	t.Parallel()
	for text, want := range map[string][]string{
		"hello world":                  {"[text][hello world]"},
		"  two  spaces  ":              {"[text][  two  spaces  ]"},
		`it's "quoted"`:                {`[text][it's "quoted"]`},
		"$(reboot) `reboot` $HOME":     {"[text][$(reboot) `reboot` $HOME]"},
		"a; reboot & b | c > d < e":    {"[text][a; reboot & b | c > d < e]"},
		`back\slash \n \\ end\`:        {`[text][back\slash \n \\ end\]`},
		"* ? [a-z] ~ {a,b} !! # -x":    {"[text][* ? [a-z] ~ {a,b} !! # -x]"},
		"-n":                           {"[text][-n]"},
		"héllo ✓":                      {"[text][héllo ✓]"},
		"100%":                         {"[text][100%]"},
		"100%sure %s%s":                {"[text][100%]", "[text][sure %]", "[text][s%]", "[text][s]"},
		"one\ntwo\r\n\tthree":          {"[text][one]", "[keyevent][KEYCODE_ENTER]", "[text][two]", "[keyevent][KEYCODE_ENTER]", "[keyevent][KEYCODE_TAB]", "[text][three]"},
		"\n":                           {"[keyevent][KEYCODE_ENTER]"},
		"' ; input keyevent 26 ; echo": {"[text][' ; input keyevent 26 ; echo]"},
		strings.Repeat("y", 1000):      {"[text][" + strings.Repeat("y", 1000) + "]"},
	} {
		test := servePhone(t, "")
		coretest.WantStatus(t, test.input(t, map[string]any{"kind": "text", "text": text}), http.StatusNoContent)
		if got := test.phone.Inputs(); !slices.Equal(got, want) {
			t.Errorf("%q arrived as %q, want %q", text, got, want)
		}
		calls := strings.Join(test.phone.Calls(), "\n")
		if len(text) > 3 && strings.Contains(calls, strings.TrimSpace(text)) {
			t.Errorf("%q is in the arguments of adb: %q", text, calls)
		}
		wantAudit(t, test.fixture, "adb.input", core.Succeeded)
		test.fixture.Security.WantNoted(t, controlled)
	}
}

func TestKeysTapsAndSwipes(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		body map[string]any
		want string
	}{
		{map[string]any{"kind": "key", "key": "HOME"}, "[keyevent][KEYCODE_HOME]"},
		{map[string]any{"kind": "key", "key": "KEYCODE_VOLUME_UP"}, "[keyevent][KEYCODE_VOLUME_UP]"},
		{map[string]any{"kind": "key", "key": "187"}, "[keyevent][187]"},
		{map[string]any{"kind": "tap", "x": 10, "y": 20}, "[tap][10][20]"},
		{map[string]any{"kind": "tap"}, "[tap][0][0]"},
		{map[string]any{"kind": "swipe", "x": 500, "y": 1500, "toX": 500, "toY": 500}, "[swipe][500][1500][500][500]"},
		{map[string]any{"kind": "swipe", "x": 1, "y": 2, "toX": 3, "toY": 4, "durationMs": 800}, "[swipe][1][2][3][4][800]"},
	} {
		served := servePhone(t, "")
		coretest.WantStatus(t, served.input(t, test.body), http.StatusNoContent)
		if got := served.phone.Inputs(); !slices.Equal(got, []string{test.want}) {
			t.Errorf("%v arrived as %q, want %q", test.body, got, test.want)
		}
	}
}

func TestInputThatCannotBeSentIsRefused(t *testing.T) {
	t.Parallel()
	test := servePhone(t, "")
	for _, body := range []map[string]any{
		{"kind": "key"},
		{"kind": "key", "key": "HOME; reboot"},
		{"kind": "text"},
		{"kind": "text", "text": "bell\a"},
		{"kind": "text", "text": "escape\x1b[A"},
		{"kind": "text", "text": "zero\x00"},
		{"kind": "text", "text": strings.Repeat("y", 1001)},
		{"kind": "text", "words": secret},
		{"kind": "tap", "x": -1},
		{"kind": "pinch"},
		{},
	} {
		if status := test.input(t, body); status != http.StatusUnprocessableEntity {
			t.Errorf("%v answered %d", body, status)
		}
	}
	for _, body := range []map[string]any{{"kind": "text", "text": strings.Repeat(secret, 400)}, {"kind": secret}} {
		if answer := test.Post("/devices/phone/adb/input", body).Body.String(); strings.Contains(answer, secret) {
			t.Errorf("the answer repeats what was typed: %s", answer)
		}
	}
	if calls := test.phone.Calls(); len(calls) != 0 {
		t.Fatalf("adb ran %q", calls)
	}
}

func TestInputTheDeviceRejectsIsAnError(t *testing.T) {
	t.Parallel()
	test := servePhone(t, "")
	test.phone.FailInput("java.lang.NullPointerException")
	coretest.WantStatus(t, test.input(t, map[string]any{"kind": "text", "text": "one\ntwo"}), http.StatusBadGateway)
	wantAudit(t, test.fixture, "adb.input", core.Failed)
	test.fixture.Security.WantNoted(t, controlled)
}
