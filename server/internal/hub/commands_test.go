//go:build darwin || linux

package hub

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/jobs"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/terminal"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (n tailnet) runJobs(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	for _, module := range n.hub.modules {
		if service, found := module.(*jobs.Service); found {
			go func() {
				defer close(finished)
				_ = service.Run(ctx)
			}()
		}
	}
	t.Cleanup(func() {
		cancel()
		until.Received(t, finished)
	})
}

func ask[Answer any](t *testing.T, joined tailnet, caller identity.Caller, method, path, body string, want int) Answer {
	t.Helper()
	recorder := httptest.NewRecorder()
	joined.handlerFor(caller).ServeHTTP(recorder, requestTo(t, method, path, body))
	coretest.WantStatus(t, recorder.Code, want)
	return coretest.Decode[Answer](t, recorder.Body.Bytes())
}

type commandHub struct {
	tailnet
	home, owner identity.Caller
	executor    node.Executor
	trust       string
}

func newCommandHub(t *testing.T) commandHub {
	t.Helper()
	home := identity.Caller{Login: "me@example.com", DeviceID: "nHOME1CNTRL", DeviceName: "home.example.ts.net"}
	owner := identity.Caller{Login: "me@example.com", DeviceID: "phone", DeviceName: "phone.example.ts.net"}
	joined := newTailnet(t, config.Hub{Environment: config.Production, AllowedLogins: []string{owner.Login}})
	if _, err := joined.hub.database.Exec(t.Context(), "INSERT INTO devices (id, name, hostname, os, addresses, online) VALUES ($1, $2, 'home', 'linux', '{100.64.0.8}', true)", home.DeviceID, home.DeviceName); err != nil {
		t.Fatal(err)
	}
	joined.runJobs(t)
	executor := terminal.New(config.Node{}, slog.New(slog.DiscardHandler))
	t.Cleanup(executor.Close)
	return commandHub{tailnet: joined, home: home, owner: owner, executor: executor, trust: "/nodes/" + home.DeviceID + "/trust/terminal"}
}

func TestASavedCommandRunsInTheShellOfItsComputerOnceAPhoneAllowedIt(t *testing.T) {
	t.Parallel()
	joined := newCommandHub(t)
	home, owner, trust := joined.home, joined.owner, joined.trust
	joined.link(t, home, joined.executor)
	coretest.WantStatus(t, joined.send(t, owner, http.MethodPut, trust, ""), http.StatusNoContent)

	folder := t.TempDir()
	wanted, err := json.Marshal(map[string]any{"name": "Count", "kind": "command", "parameters": map[string]any{
		"command": map[string]any{"nodeId": home.DeviceID, "folder": folder, "line": "printf 'one\\ntwo\\n' | wc -l && pwd && exit 4"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	saved := ask[jobs.Job](t, joined.tailnet, home, http.MethodPost, "/jobs", string(wanted), http.StatusCreated)
	runs := "/jobs/" + saved.ID + "/runs"
	coretest.WantStatus(t, joined.send(t, home, http.MethodPost, runs, ""), http.StatusConflict)
	read, err := json.Marshal(map[string]any{"updatedAt": saved.UpdatedAt})
	if err != nil {
		t.Fatal(err)
	}
	coretest.WantStatus(t, joined.send(t, home, http.MethodPut, "/jobs/"+saved.ID+"/yes", string(read)), http.StatusForbidden)
	if allowed := ask[jobs.Job](t, joined.tailnet, owner, http.MethodPut, "/jobs/"+saved.ID+"/yes", string(read), http.StatusOK); allowed.WaitsForYes {
		t.Fatalf("the command still waits: %+v", allowed)
	}

	ended := func() *jobs.JobRun {
		last := ask[jobs.Job](t, joined.tailnet, owner, http.MethodGet, "/jobs/"+saved.ID, "", http.StatusOK).LastRun
		if last == nil || last.Status == "running" {
			return nil
		}
		return last
	}
	run := ask[jobs.JobRun](t, joined.tailnet, home, http.MethodPost, runs, "", http.StatusAccepted)
	until.True(t, "the command ended", func() bool { return ended() != nil })
	if last := ended(); last.ID != run.ID || last.Status != "failed" || last.ExitCode == nil || *last.ExitCode != 4 || !last.HasOutput {
		t.Fatalf("the run is %+v", last)
	}
	printed := ask[jobs.JobOutput](t, joined.tailnet, owner, http.MethodGet, runs+"/"+run.ID+"/output", "", http.StatusOK).Text
	if lines := strings.Fields(printed); len(lines) != 2 || lines[0] != "2" || !strings.HasSuffix(lines[1], folder) {
		t.Fatalf("it printed %q", printed)
	}

	slow, err := json.Marshal(map[string]any{"parameters": map[string]any{
		"command": map[string]any{"nodeId": home.DeviceID, "folder": folder, "line": "echo begun; echo $$ >process; sleep 600"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	ask[jobs.Job](t, joined.tailnet, owner, http.MethodPatch, "/jobs/"+saved.ID, string(slow), http.StatusOK)
	long := ask[jobs.JobRun](t, joined.tailnet, owner, http.MethodPost, runs, "", http.StatusAccepted)
	output := runs + "/" + long.ID + "/output"
	until.True(t, "it shows what it prints while it runs", func() bool {
		return joined.send(t, owner, http.MethodGet, output, "") == http.StatusOK &&
			ask[jobs.JobOutput](t, joined.tailnet, owner, http.MethodGet, output, "", http.StatusOK).Text == "begun"
	})
	written, err := os.ReadFile(filepath.Join(folder, "process"))
	if err != nil {
		t.Fatal(err)
	}
	process, err := strconv.Atoi(strings.TrimSpace(string(written)))
	if err != nil {
		t.Fatal(err)
	}
	coretest.WantStatus(t, joined.send(t, owner, http.MethodPost, runs+"/"+long.ID+"/stop", ""), http.StatusNoContent)
	until.True(t, "the stopped command is gone", func() bool { return syscall.Kill(process, 0) != nil })
	until.True(t, "its run is over", func() bool { last := ended(); return last != nil && last.ID == long.ID })

	coretest.WantStatus(t, joined.send(t, owner, http.MethodDelete, trust, ""), http.StatusNoContent)
	again := ask[jobs.JobRun](t, joined.tailnet, owner, http.MethodPost, runs, "", http.StatusAccepted)
	until.True(t, "the run without trust ended", func() bool { last := ended(); return last != nil && last.ID == again.ID })
	if last := ended(); last.Status != "failed" || last.ExitCode != nil || !strings.Contains(last.Message, "terminal") {
		t.Fatalf("without trust the run is %+v", last)
	}
}

func TestASavedCommandWaitsUntilItsComputerIsLinkedAgainAndRunsOnce(t *testing.T) {
	t.Parallel()
	joined := newCommandHub(t)
	home, owner := joined.home, joined.owner
	leave := startNode(t, joined.handlerFor(home), joined.executor)
	until.True(t, "the computer is linked", func() bool { return joined.lists(t, home) })
	coretest.WantStatus(t, joined.send(t, owner, http.MethodPut, joined.trust, ""), http.StatusNoContent)

	folder := t.TempDir()
	wanted, err := json.Marshal(map[string]any{"name": "Note it", "kind": "command", "parameters": map[string]any{
		"command": map[string]any{"nodeId": home.DeviceID, "folder": folder, "line": "echo ran >>runs", "waitHours": 1},
	}})
	if err != nil {
		t.Fatal(err)
	}
	saved := ask[jobs.Job](t, joined.tailnet, owner, http.MethodPost, "/jobs", string(wanted), http.StatusCreated)
	last := func() jobs.JobRun {
		return *ask[jobs.Job](t, joined.tailnet, owner, http.MethodGet, "/jobs/"+saved.ID, "", http.StatusOK).LastRun
	}

	leave()
	until.True(t, "the computer is away", func() bool { return !joined.lists(t, home) })
	run := ask[jobs.JobRun](t, joined.tailnet, owner, http.MethodPost, "/jobs/"+saved.ID+"/runs", "", http.StatusAccepted)
	until.True(t, "the run waits", func() bool { return last().WaitUntil != nil })
	if _, err := os.Stat(filepath.Join(folder, "runs")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("it ran without its computer: %v", err)
	}

	for range 2 {
		leave = startNode(t, joined.handlerFor(home), joined.executor)
		until.True(t, "the run ended", func() bool { return last().Status == "succeeded" })
		leave()
		until.True(t, "the computer is away again", func() bool { return !joined.lists(t, home) })
	}
	if ended := last(); ended.ID != run.ID || ended.WaitUntil != nil || ended.Count != 0 {
		t.Fatalf("the run is %+v", ended)
	}
	if written, err := os.ReadFile(filepath.Join(folder, "runs")); err != nil || string(written) != "ran\n" {
		t.Fatalf("it wrote %q, %v", written, err)
	}
}
