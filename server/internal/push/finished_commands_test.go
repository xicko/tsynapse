package push

import (
	"net/http"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func TestAFinishedCommandIsTold(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.dependencies.Settings = &coretest.Settings{Values: core.SettingsValues{QuietWhileInUse: true}}
	running.UseDevices(&coretest.Devices{Items: []core.Device{{ID: coretest.Caller.DeviceID, Name: "localhost", OwnName: "Desk"}}})
	api := coretest.Serve(t, running.Service, coretest.Caller)
	desk := coretest.Caller.DeviceID
	key := "Idempotency-Key: command-1"
	coretest.WantStatus(t, api.Post("/finished-commands", map[string]any{"command": "make", "exitCode": 0, "tookSeconds": 1}).Code, http.StatusUnprocessableEntity)
	for _, step := range []struct {
		ended       map[string]any
		title, body string
	}{
		{map[string]any{"command": "pnpm build", "exitCode": 0, "tookSeconds": 252, "lastLine": "✓ built in 3.2 s"}, "pnpm build is done", ", 4 min 12 s\n✓ built in 3.2 s"},
		{map[string]any{"command": "make test", "exitCode": 2, "tookSeconds": 7500}, "make test failed", ", 2 h 5 min, exit code 2"},
		{map[string]any{"command": "true", "exitCode": 0, "tookSeconds": 0}, "true is done", ", 0 s"},
	} {
		coretest.WantStatus(t, api.Post("/finished-commands", key, step.ended).Code, http.StatusAccepted)
		sent, found := running.next()
		if !found || sent.Title != step.title || !strings.HasSuffix(sent.Body, step.body) || !strings.HasPrefix(sent.Body, "Desk, ") || sent.Quiet || sent.Key != "command:command-1" {
			t.Errorf("%v gives %+v", step.ended, sent)
		}
	}
	coretest.WantStatus(t, api.Put("/devices/"+desk+"/activity", map[string]any{"inUse": true}).Code, http.StatusNoContent)
	coretest.WantStatus(t, api.Post("/finished-commands", key, map[string]any{"command": "make", "exitCode": 1, "tookSeconds": 9}).Code, http.StatusAccepted)
	if sent, found := running.next(); !found || !sent.Quiet {
		t.Errorf("while somebody works at a computer it sends %+v", sent)
	}
}
