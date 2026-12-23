//go:build unix

package main

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type desktopApp struct {
	log   string
	quit  io.Closer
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
	app.quit, app.ended = input, ended
	t.Cleanup(func() {
		_ = input.Close()
		if err := <-ended; err != nil {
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
	if os.Geteuid() == 0 {
		t.Skip("a node does not run as root")
	}
	t.Parallel()
	laptop := prepareComputer(t, hubWithPrograms(t))
	app := laptop.openDesktopApp(t)
	waitUntil(t, "the app links the computer", func() bool { return app.says(t, "linked to the hub") == 1 })

	output := laptop.install(t, "--capabilities wake")
	if !strings.Contains(output, "linked to "+laptop.hub) {
		t.Fatalf("the installed node does not take over:\n%s", output)
	}
	waitUntil(t, "the app says why it waits", func() bool {
		return app.says(t, `"another node of this computer is running","holder":"service","hub":"`+laptop.hub+`"`) == 1
	})
	if linked := laptop.linkedNodes(t); len(linked) != 1 {
		t.Fatalf("linked = %v", linked)
	}

	if output, err := laptop.run(t, `"$HOME/.local/bin/tsyn" uninstall`); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
	waitUntil(t, "the app links the computer again", func() bool { return app.says(t, "linked to the hub") == 2 })
	if err := app.quit.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-app.ended; err != nil {
		t.Fatalf("the node of the app ended with %v", err)
	}
}
