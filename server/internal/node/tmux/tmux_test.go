package tmux

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/creack/pty"

	"github.com/xicko/tsynapse/server/internal/node/tmux/tmuxtest"
)

const awkward = "a|b #{pid} 'x' $(id) ; é✳"

func TestMain(m *testing.M) {
	tmuxtest.Intercept()
	if len(os.Args) > 1 && os.Args[1] == LauncherCommand {
		_, _ = os.Stderr.WriteString(BecomeShell(os.Args[2:]).Error())
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func mustList(t *testing.T, server Server) []Session {
	t.Helper()
	listed, err := server.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return listed
}

func one(t *testing.T, server Server) Session {
	t.Helper()
	listed := mustList(t, server)
	if len(listed) != 1 {
		t.Fatalf("%d sessions are listed, want one", len(listed))
	}
	return listed[0]
}

type screen struct {
	*exec.Cmd
	keys *os.File
}

func attach(t *testing.T, server Server, to Session, windowID string, sparesSize bool, columns, rows uint16) screen {
	t.Helper()
	program, arguments, err := server.Attach(t.Context(), to, windowID, sparesSize)
	if err != nil {
		t.Fatal(err)
	}
	client := exec.CommandContext(t.Context(), program)
	client.Args = arguments
	client.Env = append(Environment(os.Environ()), "TERM=xterm-256color")
	terminal, err := pty.StartWithSize(client, &pty.Winsize{Cols: columns, Rows: rows})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = terminal.Close() })
	go func() {
		buffer := make([]byte, 4096)
		for {
			if _, err := terminal.Read(buffer); err != nil {
				return
			}
		}
	}()
	return screen{Cmd: client, keys: terminal}
}

func clientOfProcess(server Server, process int) (Client, bool) {
	listed, _ := server.List(context.Background())
	for _, session := range listed {
		for _, client := range session.Clients {
			if client.Process == process {
				return client, true
			}
		}
	}
	return Client{}, false
}

func TestSessionsAreListedWithWhatRunsInThem(t *testing.T) {
	t.Parallel()
	computer := tmuxtest.New(t)
	server := Named(computer.Name)
	agent := computer.InstallAgent()
	folder := filepath.Join(computer.Folder, "new\nline and "+awkward)
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	literal := func(text string) string { return strings.ReplaceAll(text, "#", "##") }
	computer.Session("work", "sleep", "1000")
	computer.Run("new-window", "-d", "-t", "work:", "-n", literal(awkward), "-c", literal(folder), agent)
	computer.Run("select-pane", "-t", "work:1", "-T", literal(awkward))
	until.True(t, "both programs run", func() bool {
		windows := one(t, server).Windows
		return len(windows) == 2 && windows[0].Panes[0].Running == "sleep" && windows[1].Panes[0].Running != ""
	})
	session := one(t, server)
	if session.Name != "work" || time.Since(session.CreatedAt) > time.Hour || time.Since(session.ActiveAt) > time.Hour {
		t.Errorf("the session is %+v", session)
	}
	if first := session.Windows[0]; !first.IsActive || first.Panes[0].Agent != "" || first.Panes[0].Directory != computer.Folder {
		t.Errorf("the first window is %+v", first)
	}
	pane := session.Windows[1].Panes[0]
	if session.Windows[1].IsActive || pane.Agent != tmuxtest.Agent || pane.Running != tmuxtest.Agent {
		t.Errorf("the window of the agent is %+v", session.Windows[1])
	}
	if name := session.Windows[1].Name; name != awkward || pane.Title != awkward || pane.Directory != folder {
		t.Errorf("the name arrives as %q, the title as %q and the folder as %q", name, pane.Title, pane.Directory)
	}
}

func TestNothingIsListedWithoutTmux(t *testing.T) {
	t.Parallel()
	computer := tmuxtest.New(t)
	missing := Named(computer.Name)
	missing.find = func(context.Context) (string, error) { return "", exec.ErrNotFound }
	silent := OfTheOwner()
	silent.where = func() []string { return nil }
	for what, server := range map[string]Server{"no server": Named(computer.Name), "no program": missing, "no socket": silent} {
		if listed, err := server.List(t.Context()); !errors.Is(err, ErrNotRunning) || len(listed) != 0 {
			t.Errorf("%s: %v, %v", what, listed, err)
		}
	}
}

func TestAClientSeesTheWindowThatWasChosen(t *testing.T) {
	t.Parallel()
	computer := tmuxtest.New(t)
	server := Named(computer.Name)
	computer.Session("-odd; name", "sleep", "1000")
	computer.Run("new-window", "-d", "-t", "$0:", "sleep", "1000")
	session := one(t, server)
	second := session.Windows[1].ID
	client := attach(t, server, session, second, false, 60, 20)
	until.True(t, "the client is attached", func() bool {
		_, found := clientOfProcess(server, client.Process.Pid)
		return found
	})
	if active := one(t, server).Windows[1]; !active.IsActive || active.ID != second {
		t.Errorf("the chosen window is %+v", active)
	}
	if size := computer.Show("$0:", "#{window_width}"); size != "60" {
		t.Errorf("the window is %s columns wide, want those of its only client", size)
	}
}

func TestAnotherScreenKeepsItsSize(t *testing.T) {
	t.Parallel()
	computer := tmuxtest.New(t)
	server := Named(computer.Name)
	computer.Session("work", "sleep", "1000")
	desk := attach(t, server, one(t, server), "", false, 150, 50)
	until.True(t, "the window has the size of the desk", func() bool { return computer.Show("work:", "#{window_width}") == "150" })
	phone := attach(t, server, one(t, server), "", true, 50, 30)
	var held Client
	until.True(t, "both are attached", func() bool {
		var found bool
		held, found = clientOfProcess(server, phone.Process.Pid)
		return found && len(one(t, server).Clients) == 2
	})
	hasWidth := func(want string) func() bool {
		return func() bool { return computer.Show("work:", "#{window_width}") == want }
	}
	if !hasWidth("150")() || !held.SparesSize() {
		t.Fatalf("the window is %s columns wide after a phone came, and the phone is %+v", computer.Show("work:", "#{window_width}"), held)
	}
	if _, err := phone.keys.WriteString("typed on the phone"); err != nil {
		t.Fatal(err)
	}
	until.True(t, "the keys arrive", func() bool {
		return strings.Contains(computer.Run("capture-pane", "-p", "-t", "work:"), "typed on the phone")
	})
	if !hasWidth("150")() {
		t.Fatal("typing on the phone changed the size of the desk")
	}
	if _, err := desk.keys.WriteString("typed at the desk"); err != nil {
		t.Fatal(err)
	}
	until.True(t, "the keys arrive", func() bool {
		return strings.Contains(computer.Run("capture-pane", "-p", "-t", "work:"), "typed at the desk")
	})
	if err := server.SpareSize(t.Context(), held, false); err != nil {
		t.Fatal(err)
	}
	until.True(t, "the window fits to the phone", hasWidth("50"))
	held, _ = clientOfProcess(server, phone.Process.Pid)
	if err := server.SpareSize(t.Context(), held, true); err != nil {
		t.Fatal(err)
	}
	until.True(t, "the desk has its size back", hasWidth("150"))
}

func TestASessionEndsAlone(t *testing.T) {
	t.Parallel()
	computer := tmuxtest.New(t)
	server := Named(computer.Name)
	computer.Session("one", "sleep", "1000")
	computer.Session("two", "sleep", "1000")
	ending := mustList(t, server)[0]
	if err := server.End(t.Context(), ending.ID); err != nil {
		t.Fatal(err)
	}
	if left := one(t, server); left.ID == ending.ID {
		t.Errorf("%q is left", left.Name)
	}
	if err := server.End(t.Context(), ending.ID); !errors.Is(err, ErrGone) {
		t.Errorf("ending it twice: %v", err)
	}
	stranger := "1-1-" + strings.Split(one(t, server).ID, "-")[2]
	if err := server.End(t.Context(), stranger); !errors.Is(err, ErrGone) || len(mustList(t, server)) != 1 {
		t.Errorf("a session of another server: %v", err)
	}
}

func TestAgentsAreRecognized(t *testing.T) {
	t.Parallel()
	for name, running := range map[string]process{
		"claude": {path: "/home/me/.local/share/claude/versions/2.1.0", arguments: []string{"anything"}},
		"codex":  {path: "/usr/bin/node", arguments: []string{"node", "--no-warnings", "/usr/lib/node_modules/@openai/codex/bin/codex.js", "--yolo"}},
		"gemini": {path: "/usr/bin/node", arguments: []string{"/usr/bin/node", "/usr/local/bin/gemini"}},
		"aider":  {path: "/usr/bin/python3.12", arguments: []string{"python3", "/usr/local/bin/aider"}},
		"omp":    {path: "/usr/bin/bun", arguments: []string{"omp"}},
		"amp":    {path: "/usr/bin/dash", arguments: []string{"sh", "-c", "/usr/bin/amp --verbose"}},
	} {
		if found := agentIn(running); found != name {
			t.Errorf("%+v is %q, want %s", running, found, name)
		}
	}
	for _, running := range []process{
		{},
		{path: "/bin/zsh", arguments: []string{"-zsh"}},
		{path: "/usr/bin/vim", arguments: []string{"vim", "claude"}},
		{path: "/usr/bin/node", arguments: []string{"node", "server.js", "codex"}},
		{path: "/usr/bin/node", arguments: []string{"node"}},
		{path: "/bin/bash", arguments: []string{"bash", "-c", "ls claude"}},
	} {
		if found := agentIn(running); found != "" {
			t.Errorf("%+v is %q, want no agent", running, found)
		}
	}
}

func TestOldVersionsCannotSpareASize(t *testing.T) {
	t.Parallel()
	for version, can := range map[string]bool{"3.7b": true, "3.2": true, "3.1c": false, "2.9a": false, "4.0": true, "next-3.9": true, "next-3.1": false, "openbsd-7.6": true, "master": true} {
		if (Session{version: version}).CanSpareSize() != can {
			t.Errorf("%s: want %t", version, can)
		}
	}
}

func TestTheServerOfThisTerminalIsNotInherited(t *testing.T) {
	t.Parallel()
	inherited := []string{"HOME=/home/me", "TMUX=/tmp/tmux-1/default,1,0", "TMUX_PANE=%1", "TMUX_TMPDIR=/run/me", "TSYN_HUB=x"}
	if kept := Environment(inherited); !slices.Equal(kept, []string{"HOME=/home/me", "TMUX_TMPDIR=/run/me"}) {
		t.Errorf("a client gets %q", kept)
	}
}

func TestAnAgentIsFoundOnlyWhereItIsAloneInItsFolder(t *testing.T) {
	t.Parallel()
	computer := tmuxtest.New(t)
	agent, shop, site := computer.InstallAgent(), t.TempDir(), t.TempDir()
	computer.Session("work", "/bin/sh")
	computer.Run("new-window", "-d", "-t", "work:", "-c", shop, agent)
	computer.Run("new-window", "-d", "-t", "work:", "-c", site, agent)
	server := Named(computer.Name)
	window := func(folder string) (found Spot, isOnly bool) {
		return server.onlyWindow(t.Context(), tmuxtest.Agent, folder)
	}
	until.True(t, "the agents have begun", func() bool {
		_, inShop := window(shop)
		_, inSite := window(site)
		return inShop && inSite
	})
	inShop, _ := window(shop)
	inSite, _ := window(site)
	if inShop.SessionID != inSite.SessionID || inShop.WindowID == inSite.WindowID {
		t.Fatalf("the agents are in %+v and %+v", inShop, inSite)
	}
	if elsewhere, isOnly := window(t.TempDir()); isOnly {
		t.Fatalf("an agent is found where none is: %+v", elsewhere)
	}
	computer.Run("new-window", "-d", "-t", "work:", "-c", shop, agent)
	until.True(t, "two agents in one folder are no answer", func() bool {
		_, isOnly := window(shop)
		return !isOnly
	})
	if !server.hasAgent(t.Context(), inShop, tmuxtest.Agent) {
		t.Fatal("the first agent is gone because a second one came")
	}
	computer.Run("kill-window", "-t", "@"+inShop.WindowID)
	until.True(t, "a closed window has no agent", func() bool { return !server.hasAgent(t.Context(), inShop, tmuxtest.Agent) })
}
