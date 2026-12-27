//go:build unix

package main

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/config"
)

type desktopApp struct {
	log   string
	input io.WriteCloser
	ended <-chan error
}

func (c newComputer) openDesktopApp(t *testing.T) desktopApp {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	app := desktopApp{log: filepath.Join(t.TempDir(), "app.log")}
	log, err := os.Create(app.log)
	if err != nil {
		t.Fatal(err)
	}
	node := exec.CommandContext(t.Context(), executable, "node")
	node.Stderr = log
	node.Env = []string{
		"HOME=" + c.home, "PATH=/usr/bin:/bin", roleSetting + "=" + programRole, exitAtOnce,
		"TSYN_HUB_URL=" + c.hub, "TSYN_NODE_STOP_WITH_INPUT=true", "TSYN_NODE_CAPABILITIES=battery,wake",
	}
	input, err := node.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := node.Start(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan error, 1)
	go func() {
		ended <- node.Wait()
		close(ended)
	}()
	app.input, app.ended = input, ended
	t.Cleanup(func() {
		_ = input.Close()
		if err := until.Received(t, ended); err != nil {
			t.Log(err)
		}
		_ = log.Close()
	})
	return app
}

func (a desktopApp) says(t *testing.T, words string) int {
	t.Helper()
	content, err := os.ReadFile(a.log)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Count(string(content), words)
}

func TestTheDesktopAppAndTheInstalledNodeShareOneComputer(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	if os.Geteuid() == 0 {
		t.Skip("a node does not run as root")
	}
	t.Parallel()
	laptop := prepareComputer(t, hubWithPrograms(t))
	app := laptop.openDesktopApp(t)
	until.True(t, "the app links the computer", func() bool { return app.says(t, "linked to the hub") == 1 })

	output := laptop.install(t, "--capabilities wake")
	if !strings.Contains(output, "linked to "+laptop.hub) {
		t.Fatalf("the installed node does not take over:\n%s", output)
	}
	until.True(t, "the app says why it waits", func() bool {
		return app.says(t, `"another node of this computer is running","holder":"service","hub":"`+laptop.hub+`"`) == 1
	})
	if linked := laptop.linkedNodes(t); len(linked) != 1 {
		t.Fatalf("linked = %v", linked)
	}

	if output, err := laptop.run(t, `"$HOME/.local/bin/tsyn" uninstall`); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
	until.True(t, "the app links the computer again", func() bool { return app.says(t, "linked to the hub") == 2 })
	if err := app.input.Close(); err != nil {
		t.Fatal(err)
	}
	if err := until.Received(t, app.ended); err != nil {
		t.Fatalf("the node of the app ended with %v", err)
	}
}

func TestTheDesktopAppChangesASettingWithoutANewLink(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	if os.Geteuid() == 0 {
		t.Skip("a node does not run as root")
	}
	t.Parallel()
	laptop := prepareComputer(t, hubWithPrograms(t))
	app := laptop.openDesktopApp(t)
	until.True(t, "the app links the computer", func() bool { return app.says(t, "linked to the hub") == 1 })
	change := func(live config.Live) {
		t.Helper()
		line, err := json.Marshal(live)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := app.input.Write(append(line, '\n')); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := io.WriteString(app.input, "not a change\n"); err != nil {
		t.Fatal(err)
	}
	change(config.Live{Capabilities: []string{"wake", "files"}, ReceiveDir: laptop.home})
	until.True(t, "files are on", func() bool { return laptop.offers(t, "files") })
	change(config.Live{Capabilities: []string{"wake"}})
	until.True(t, "files are off", func() bool { return !laptop.offers(t, "files") })
	if links := app.says(t, "linked to the hub"); links != 1 || app.says(t, `"a capability was turned off","capability":"files"`) != 1 {
		t.Fatalf("the node linked %d times", links)
	}
}

func (c newComputer) offers(t *testing.T, capability string) bool {
	t.Helper()
	return slices.ContainsFunc(c.linkedNodes(t), func(node linkedNode) bool { return slices.Contains(node.Capabilities, capability) })
}
