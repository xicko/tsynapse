//go:build darwin || linux

package hub

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/executabletest"
	"github.com/xicko/tsynapse/server/internal/node/terminal"
	"github.com/xicko/tsynapse/server/internal/terminals"
)

func (n tailnet) runTerminals(t *testing.T) (stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	for _, module := range n.hub.modules {
		if service, found := module.(*terminals.Service); found {
			go func() {
				defer close(finished)
				_ = service.Run(ctx)
			}()
		}
	}
	stop = func() {
		cancel()
		until.Received(t, finished)
	}
	t.Cleanup(stop)
	return stop
}

func TestAShellLivesAsLongAsTheOwnerAllowsIt(t *testing.T) {
	t.Parallel()
	home := identity.Caller{Login: "me@example.com", DeviceID: "nHOME1CNTRL", DeviceName: "home.example.ts.net"}
	owner := identity.Caller{Login: "me@example.com", DeviceID: "phone", DeviceName: "phone.example.ts.net"}
	folder := t.TempDir()
	shell := filepath.Join(folder, "shell")
	if err := executabletest.WriteFile(shell, []byte("#!/bin/sh\necho $$ >"+folder+"/process\nsleep 600\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	executor := terminal.New(config.Node{Shell: shell}, slog.New(slog.DiscardHandler))
	t.Cleanup(executor.Close)
	joined := newTailnet(t, config.Hub{Environment: config.Production, AllowedLogins: []string{owner.Login}})
	stop := joined.runTerminals(t)

	var current atomic.Pointer[http.Handler]
	use := func(handler http.Handler) { current.Store(&handler) }
	use(joined.handlerFor(home))
	connections := make(chan net.Conn, 64)
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		(*current.Load()).ServeHTTP(response, request)
	}))
	server.Config.ConnContext = func(ctx context.Context, connection net.Conn) context.Context {
		connections <- connection
		return ctx
	}
	server.Start()
	t.Cleanup(server.Close)
	linked, err := node.New(t.Context(), config.Node{HubURL: server.URL, Capabilities: []string{"terminal"}}, []node.Executor{executor}, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	finished := make(chan struct{})
	ctx, unlink := context.WithCancel(context.Background())
	go func() {
		defer close(finished)
		_ = linked.Run(ctx)
	}()
	t.Cleanup(func() {
		unlink()
		until.Received(t, finished)
	})
	until.True(t, "the computer is linked", func() bool { return joined.lists(t, home) })

	trust := "/nodes/" + home.DeviceID + "/trust/terminal"
	coretest.WantStatus(t, joined.send(t, owner, http.MethodPut, trust, ""), http.StatusNoContent)
	coretest.WantStatus(t, joined.send(t, owner, http.MethodPost, "/terminals", `{"nodeId":"`+home.DeviceID+`"}`), http.StatusCreated)
	process := 0
	until.True(t, "the shell runs", func() bool {
		written, _ := os.ReadFile(filepath.Join(folder, "process"))
		process, _ = strconv.Atoi(strings.TrimSpace(string(written)))
		return process > 0
	})
	isRunning := func() bool { return syscall.Kill(process, 0) == nil }
	listed := func() terminals.TerminalList {
		recorder := httptest.NewRecorder()
		joined.handlerFor(owner).ServeHTTP(recorder, requestTo(t, http.MethodGet, "/terminals", ""))
		return coretest.Decode[terminals.TerminalList](t, recorder.Body.Bytes())
	}

	stop()
	joined = tailnet{hub: New(joined.hub.config, joined.hub.database, slog.New(slog.DiscardHandler))}
	joined.runTerminals(t)
	use(joined.handlerFor(home))
	for len(connections) > 0 {
		_ = until.Received(t, connections).Close()
	}
	until.True(t, "the terminal is back after a restart of the hub", func() bool {
		items := listed().Items
		return len(items) == 1 && !items[0].Away
	})
	if !isRunning() {
		t.Fatal("the shell ended with the hub")
	}

	coretest.WantStatus(t, joined.send(t, owner, http.MethodDelete, trust, ""), http.StatusNoContent)
	until.True(t, "the shell ended with the right to use it", func() bool { return !isRunning() })
	until.True(t, "nothing is listed", func() bool { return len(listed().Items) == 0 })
}
