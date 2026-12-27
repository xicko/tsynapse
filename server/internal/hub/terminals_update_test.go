//go:build darwin || linux

package hub

import (
	"log/slog"
	"net/http"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/terminal"
	"github.com/xicko/tsynapse/server/internal/node/tmux/tmuxtest"
)

func TestOnlyAShellThatEndsWithItsNodeHoldsAnUpdateBack(t *testing.T) {
	t.Parallel()
	phone := identity.Caller{Login: desk.Login, DeviceID: "phone", DeviceName: "phone.example.ts.net"}
	for name, expected := range map[string]struct {
		settings config.Node
		obstacle string
	}{
		"directly": {settings: config.Node{}, obstacle: "a terminal is open"},
		"in tmux":  {settings: config.Node{StateDir: tmuxtest.StateFolder(t)}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			joined := newTailnet(t, config.Hub{Environment: config.Production, AllowedLogins: []string{phone.Login}})
			joined.runTerminals(t)
			settings := expected.settings
			settings.HubURL, settings.Capabilities, settings.Shell = joined.serve(t, desk, phone.Login).URL, []string{"terminal"}, "/bin/sh"
			executor := terminal.New(settings, slog.New(slog.DiscardHandler))
			t.Cleanup(executor.Close)
			linked, err := node.New(t.Context(), settings, []node.Executor{executor}, slog.New(slog.DiscardHandler))
			if err != nil {
				t.Fatal(err)
			}
			finished := make(chan struct{})
			go func() {
				defer close(finished)
				_ = linked.Run(t.Context())
			}()
			t.Cleanup(func() { until.Received(t, finished) })
			until.True(t, "the computer is linked", func() bool { return joined.lists(t, desk) })

			coretest.WantStatus(t, joined.send(t, phone, http.MethodPut, "/nodes/"+desk.DeviceID+"/trust/terminal", ""), http.StatusNoContent)
			coretest.WantStatus(t, joined.send(t, phone, http.MethodPost, "/terminals", `{"nodeId":"`+desk.DeviceID+`"}`), http.StatusCreated)
			obstacle := ""
			if expected.obstacle == "" {
				until.True(t, "the node may rest", func() bool {
					obstacle = linked.Rest()
					return obstacle == ""
				})
				return
			}
			if obstacle = linked.Rest(); obstacle != expected.obstacle {
				t.Fatalf("Rest() = %q, want %q", obstacle, expected.obstacle)
			}
		})
	}
}
