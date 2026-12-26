package hub

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/push"
)

func TestTheHubLooksAfterADeviceWithBark(t *testing.T) {
	t.Parallel()
	running := New(config.Hub{Environment: config.Development, FilesDir: t.TempDir()}, databasetest.New(t), slog.New(slog.DiscardHandler))
	handler, _, err := running.Handler(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/api/v1/devices/nDEVELOPER/bark", strings.NewReader(`{"address":"https://bark.example.com/0123456789abcdef"}`))
	request.Host = "localhost"
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	coretest.WantStatus(t, recorder.Code, http.StatusOK)
	found := 0
	for _, module := range running.modules {
		service, isPush := module.(*push.Service)
		if !isPush {
			continue
		}
		for _, check := range service.Checks() {
			findings, err := check.Look(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			found += len(findings)
		}
	}
	if found != 2 {
		t.Errorf("the hub looked at %d things, want Bark and the device", found)
	}
}
