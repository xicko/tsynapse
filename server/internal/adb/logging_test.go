package adb

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func logTo(service *Service) *bytes.Buffer {
	logs := &bytes.Buffer{}
	service.dependencies.Logger = slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	return logs
}

func failing(message string) *fakeNode {
	node := listing()
	node.list = func(context.Context) error { return nodelink.Errorf(nodelink.CodeUnavailable, "%s", message) }
	return node
}

func TestAListingErrorIsAnsweredOrLoggedButNotBoth(t *testing.T) {
	t.Parallel()
	service, _, nodes := newService(map[string]*fakeNode{"broken": failing("adb is broken"), "server": listing(inState("device"))}, phone)
	logs := logTo(service)
	api := coretest.Serve(t, service, coretest.Caller)

	response := api.Get("/adb/connections")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if got := logs.String(); !strings.Contains(got, "node=broken") || !strings.Contains(got, "adb is broken") {
		t.Errorf("the log does not name the node that failed: %q", got)
	}

	logs.Reset()
	nodes.unlink("server")
	response = api.Get("/adb/connections")
	coretest.WantStatus(t, response.Code, http.StatusServiceUnavailable)
	if !strings.Contains(response.Body.String(), "adb is broken") {
		t.Errorf("the answer hides the reason: %s", response.Body)
	}
	if logs.Len() != 0 {
		t.Errorf("the answered error is also in the log: %q", logs)
	}
}

func TestANodeCannotFillTheLog(t *testing.T) {
	t.Parallel()
	flood := strings.Repeat("é", 1<<20)
	t.Run("while listing", func(t *testing.T) {
		t.Parallel()
		service, _, _ := newService(map[string]*fakeNode{"broken": failing(flood), "server": listing()}, phone)
		logs := logTo(service)
		coretest.WantStatus(t, coretest.Serve(t, service, coretest.Caller).Get("/adb/connections").Code, http.StatusOK)
		wantShortLog(t, logs)
	})
	t.Run("while connecting", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			refusing := listing()
			refusing.connect = func(context.Context, string) (nodelink.ADBDevice, error) {
				return nodelink.ADBDevice{}, nodelink.Errorf(nodelink.CodeUnavailable, "%s", flood)
			}
			service, _, nodes := newService(map[string]*fakeNode{"broken": failing(flood), "refusing": refusing}, phone)
			logs := logTo(service)
			startService(t, service)
			wantConnects(t, nodes, "refusing connect "+phoneSerial)
			wantShortLog(t, logs)
		})
	})
}

func wantShortLog(t *testing.T, logs *bytes.Buffer) {
	t.Helper()
	if logs.Len() == 0 || logs.Len() > 2<<10 {
		t.Errorf("the log has %d bytes, want a short line", logs.Len())
	}
	if strings.Contains(logs.String(), `\x`) || strings.Contains(logs.String(), `\ufffd`) {
		t.Error("the message was cut inside a character")
	}
}
