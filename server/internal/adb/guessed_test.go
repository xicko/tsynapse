package adb

import (
	"net/http"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func TestSecretsAreNotSentToAPortThatWasOnlyTried(t *testing.T) {
	t.Parallel()
	guessed := phone
	guessed.ADBGuessed = true
	tests := map[string]struct {
		path   string
		body   map[string]any
		status int
		calls  int
	}{
		"a PIN":     {"/unlock", map[string]any{"pin": "2580"}, http.StatusConflict, 0},
		"text":      {"/input", map[string]any{"kind": "text", "text": "a secret"}, http.StatusConflict, 0},
		"a key":     {"/input", map[string]any{"kind": "key", "key": "HOME"}, http.StatusNoContent, 1},
		"a command": {"/commands", map[string]any{"arguments": []string{"shell", "id"}}, http.StatusOK, 1},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api, _, nodes := serve(t, map[string]*fakeNode{"desk": listing(inState(stateReady))}, guessed)
			coretest.WantStatus(t, api.Post("/devices/phone/adb"+test.path, test.body).Code, test.status)
			if calls := nodes.calls(); len(calls) != test.calls {
				t.Fatalf("calls = %q, want %d", calls, test.calls)
			}
		})
	}
	api, fixture, _ := serve(t, map[string]*fakeNode{"desk": listing(inState(stateReady))}, guessed)
	coretest.WantStatus(t, api.Post("/devices/phone/adb/unlock", map[string]any{"pin": "2580"}).Code, http.StatusConflict)
	wantAudit(t, fixture, "adb.unlock", core.Refused)
}
