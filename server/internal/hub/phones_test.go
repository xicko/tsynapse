//go:build darwin || linux

package hub

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/node/adb"
	"github.com/xicko/tsynapse/server/internal/node/adb/adbtest"
	"github.com/xicko/tsynapse/server/internal/node/terminal"
	"github.com/xicko/tsynapse/server/internal/terminals"
)

func TestAPhoneIsShownLiveAsLongAsADBMayBeUsed(t *testing.T) {
	t.Parallel()
	home := identity.Caller{Login: "me@example.com", DeviceID: "nHOME1CNTRL", DeviceName: "home.example.ts.net"}
	owner := identity.Caller{Login: "me@example.com", DeviceID: "phone", DeviceName: "phone.example.ts.net"}
	phone := adbtest.New(t)
	phone.List("100.64.0.7:5555 device")
	logger := slog.New(slog.DiscardHandler)
	executor := adb.New(config.Node{ADBPath: phone.Path}, logger)
	t.Cleanup(executor.Close)
	executor.ShowLiveIn(terminal.ForPhones(logger, executor.LiveView))
	joined := newTailnet(t, config.Hub{Environment: config.Production, AllowedLogins: []string{owner.Login}})
	joined.runTerminals(t)
	joined.link(t, home, executor)

	const wanted = `{"deviceId":"phone","arguments":["logcat"]}`
	coretest.WantStatus(t, joined.post(t, owner, "/terminals", wanted), http.StatusServiceUnavailable)
	trust := "/nodes/" + home.DeviceID + "/trust/adb"
	coretest.WantStatus(t, joined.send(t, owner, http.MethodPut, trust, ""), http.StatusNoContent)
	coretest.WantStatus(t, joined.post(t, owner, "/terminals", wanted), http.StatusCreated)
	process := 0
	until.True(t, "logcat runs", func() bool {
		process, _ = strconv.Atoi(strings.TrimSpace(phone.Read("logcat")))
		return process > 0
	})

	coretest.WantStatus(t, joined.send(t, owner, http.MethodDelete, trust, ""), http.StatusNoContent)
	until.True(t, "logcat ended with the right to use ADB", func() bool { return syscall.Kill(process, 0) != nil })
	until.True(t, "nothing is listed", func() bool {
		recorder := httptest.NewRecorder()
		joined.handlerFor(owner).ServeHTTP(recorder, requestTo(t, http.MethodGet, "/terminals", ""))
		return len(coretest.Decode[terminals.TerminalList](t, recorder.Body.Bytes()).Items) == 0
	})
}
