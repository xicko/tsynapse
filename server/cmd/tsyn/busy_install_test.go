//go:build unix

package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestInstallingAgainEndsNoTerminalWithoutAWord(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	if os.Geteuid() == 0 {
		t.Skip("a node does not run as root")
	}
	settings := hubSettings(t, databasetest.New(t).Config().ConnString(), t.TempDir())
	settings.ProgramsDir = programsWithThisOne(t)
	settings.TrustedNodes = config.TrustedNodes{nodelink.CapabilityTerminal: {IDs: []string{"nDEVELOPER"}}}
	address, _ := startHub(t, settings)
	laptop := prepareComputer(t, address)
	laptop.install(t, "--capabilities wake,terminal")
	first := runningNode(laptop.state)

	type opened struct {
		ID    string `json:"id"`
		Ended bool   `json:"ended"`
	}
	var terminal opened
	answer := call(t, http.MethodPost, laptop.hub+"/api/v1/terminals", `{"nodeId":"nDEVELOPER","columns":80,"rows":24,"withoutTmux":true}`, map[string]string{"Content-Type": "application/json"})
	if err := json.Unmarshal(answer, &terminal); err != nil || terminal.ID == "" {
		t.Fatalf("no terminal opened: %s", answer)
	}

	output, err := laptop.run(t, "curl -fsSL "+laptop.hub+"/api/v1/install.sh | sh")
	var ended *exec.ExitError
	if !errors.As(err, &ended) || ended.ExitCode() != tryLater || !strings.Contains(output, "a terminal or a command") || !strings.Contains(output, "--when-busy wait") {
		t.Fatalf("the installation ended with %v:\n%s", err, output)
	}
	output, err = laptop.run(t, `"$HOME/.local/bin/tsyn" uninstall`)
	if !errors.As(err, &ended) || ended.ExitCode() != tryLater || !strings.Contains(output, "a terminal or a command") {
		t.Fatalf("the removal ended with %v:\n%s", err, output)
	}
	if now := runningNode(laptop.state); now != first {
		t.Fatalf("the node %d was replaced by %d", first, now)
	}

	waiting := make(chan string, 1)
	go func() { waiting <- laptop.install(t, "--when-busy wait") }()
	call(t, http.MethodDelete, laptop.hub+"/api/v1/terminals/"+terminal.ID, "", nil)
	if output := until.Received(t, waiting); !strings.Contains(output, "linked to "+laptop.hub) {
		t.Fatalf("it did not go on after the terminal was closed:\n%s", output)
	}
	if now := runningNode(laptop.state); now == first || now == 0 {
		t.Fatalf("the node %d was not replaced: %d", first, now)
	}
}
