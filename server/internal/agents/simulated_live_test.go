//go:build linux

package agents_test

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

func TestLiveAnAgentTriesItsBuildOnASimulatedPhone(t *testing.T) {
	build, app := os.Getenv("TSYN_LIVE_SIMULATED_APK"), os.Getenv("TSYN_LIVE_SIMULATED_APP")
	if build == "" || app == "" {
		t.Skip("set TSYN_LIVE_SIMULATED_APK to an APK and TSYN_LIVE_SIMULATED_APP to its package")
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	folder := computer.Folder("app")
	content, err := os.ReadFile(build)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "app.apk"), content, 0o600); err != nil {
		t.Fatal(err)
	}
	s.startNodeWith("workshop", computer, func(settings *config.Node) { settings.ADBPath, settings.StateDir = "adb", t.TempDir() })
	session := s.start("crew list_phones {}", target("workshop", "claude", folder))[0]
	defer func() {
		for _, text := range messages(s.timeline(session.ID)) {
			t.Log(text)
		}
	}()
	isTold := func(answer string) bool {
		return slices.ContainsFunc(messages(s.timeline(session.ID)), func(text string) bool { return strings.Contains(text, answer) })
	}
	step := func(tool, arguments, answer string) {
		t.Helper()
		coretest.WantStatus(t, s.say(session.ID, "crew "+tool+" "+arguments), http.StatusAccepted)
		until.True(t, tool+" answers "+answer, func() bool { return isTold(answer) })
	}
	until.True(t, "the session has a simulated phone", func() bool {
		s.say(session.ID, "crew list_phones {}")
		time.Sleep(time.Second)
		return isTold("- simulated: yours at once.")
	})
	step("take_phone", `{"phone":"simulated"}`, "You hold the simulated phone now.")
	step("install_app", `{"file":"app.apk"}`, "The build is on the simulated phone now.")
	step("look_at_phone", "{}", "This is the screen of the simulated phone.")
	step("open_app", `{"app":"`+app+`"}`, "> app "+app)
	step("open_app", `{"app":"com.example.missing"}`, "This app is not on the simulated phone")
	step("read_app_log", `{"app":"`+app+`","lines":5}`, "The last lines in the log")
	step("give_back_phone", "{}", "You gave the simulated phone back.")
}
