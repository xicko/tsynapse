//go:build darwin || linux

package terminal

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/node/executabletest"
	"github.com/xicko/tsynapse/server/internal/node/tmux"
	"github.com/xicko/tsynapse/server/internal/node/tmux/tmuxtest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type tmuxRig struct {
	*link
	t        *testing.T
	computer *tmuxtest.Computer
	executor *Executor
}

func newTmuxRig(t *testing.T) *tmuxRig {
	t.Helper()
	computer := tmuxtest.New(t)
	executor := newExecutor(t)
	executor.tmux = tmux.Named(computer.Name)
	executor.limits.tmux = 50 * time.Millisecond
	return &tmuxRig{link: linkTo(t, executor.Handlers(&fakeHub{device: "hub"})), t: t, computer: computer, executor: executor}
}

func (r *tmuxRig) list() []nodelink.TmuxSession {
	r.t.Helper()
	var answer nodelink.TmuxList
	if err := r.hub.Call(r.t.Context(), nodelink.MethodTmuxList, struct{}{}, &answer); err != nil {
		r.t.Fatal(err)
	}
	return answer.Sessions
}

func (r *tmuxRig) only() nodelink.TmuxSession {
	r.t.Helper()
	listed := r.list()
	if len(listed) != 1 {
		r.t.Fatalf("%d sessions are listed, want one", len(listed))
	}
	return listed[0]
}

func (r *tmuxRig) try(request nodelink.TmuxAttach) (*kept, *nodelink.TmuxView, error) {
	r.t.Helper()
	request.KeepAs, request.Columns, request.Rows = uuid.NewString(), 60, 20
	stream, err := r.hub.Open(r.t.Context(), nodelink.MethodTmuxAttach, request)
	if err != nil {
		return nil, nil, err
	}
	opened := &kept{terminal: &terminal{t: r.t, stream: stream}, id: request.KeepAs}
	var first nodelink.TerminalOutput
	if err := stream.Receive(r.t.Context(), &first); err != nil {
		return nil, nil, stream.Result(r.t.Context(), nil)
	}
	if first.Kept == nil || first.Tmux == nil {
		r.t.Fatalf("the first frame is %+v", first)
	}
	return opened, first.Tmux, nil
}

func (r *tmuxRig) attach(request nodelink.TmuxAttach) (*kept, *nodelink.TmuxView) {
	r.t.Helper()
	opened, view, err := r.try(request)
	if err != nil {
		r.t.Fatal(err)
	}
	return opened, view
}

func (r *tmuxRig) change(request nodelink.TmuxChange) nodelink.TmuxView {
	r.t.Helper()
	var view nodelink.TmuxView
	if err := r.hub.Call(r.t.Context(), nodelink.MethodTmuxChange, request, &view); err != nil {
		r.t.Fatal(err)
	}
	return view
}

func (r *tmuxRig) fit(terminalID string, fits bool) nodelink.TmuxView {
	r.t.Helper()
	return r.change(nodelink.TmuxChange{TerminalID: terminalID, Fits: &fits})
}

func (r *tmuxRig) waitForWidth(target, width string) {
	r.t.Helper()
	until.True(r.t, "the window is "+width+" columns wide", func() bool {
		return r.computer.Show(target, "#{window_width}") == width
	})
}

func (r *tmuxRig) shell(target string) []int {
	r.t.Helper()
	process, err := strconv.Atoi(r.computer.Show(target, "#{pane_pid}"))
	if err != nil {
		r.t.Fatal(err)
	}
	return []int{process}
}

func TestATmuxSessionIsShownAndGoesOnWithoutItsTerminal(t *testing.T) {
	t.Parallel()
	for how, leave := range map[string]func(r *tmuxRig, terminalID string){
		"it is closed": func(r *tmuxRig, terminalID string) {
			if err := r.hub.Call(r.t.Context(), nodelink.MethodTerminalClose, nodelink.TerminalClose{TerminalID: terminalID}, nil); err != nil {
				r.t.Fatal(err)
			}
		},
		"terminals are turned off": func(r *tmuxRig, _ string) { r.executor.TurnOff() },
		"the node stops":           func(r *tmuxRig, _ string) { r.executor.Close() },
		"nobody looks at it":       func(r *tmuxRig, _ string) { r.executor.end(errLeftAlone, r.executor.of(&fakeHub{device: "hub"})...) },
	} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			r := newTmuxRig(t)
			r.computer.Session("work", "/bin/sh")
			agent := r.computer.InstallAgent()
			r.computer.Run("new-window", "-d", "-t", "work:", agent)
			shells := append(r.shell("work:0"), r.shell("work:1")...)
			until.True(t, "the agent runs", func() bool { return r.only().Windows[1].Panes[0].Agent == tmuxtest.Agent })
			listed := r.only()
			if listed.Attached != 0 || len(listed.TerminalIDs) != 0 || listed.Name != "work" {
				t.Fatalf("the session is %+v", listed)
			}
			opened, view := r.attach(nodelink.TmuxAttach{SessionID: listed.ID, WindowID: listed.Windows[0].ID})
			if !view.Fits || view.Others != 0 || view.Name != "work" || view.SessionID != listed.ID {
				t.Fatalf("the terminal shows %+v", view)
			}
			opened.look(true)
			opened.waitFor("[work]")
			opened.enter("echo typed-$((40+2))")
			opened.waitFor("typed-42")
			r.waitForWidth("work:", "60")
			if again := r.only(); again.Attached != 0 || !slices.Equal(again.TerminalIDs, []string{opened.id}) {
				t.Fatalf("with its terminal the session is %+v", again)
			}
			if view := r.change(nodelink.TmuxChange{TerminalID: opened.id, WindowID: listed.Windows[1].ID}); !view.Fits {
				t.Fatalf("with its other window the terminal shows %+v", view)
			}
			if !r.only().Windows[1].IsActive {
				t.Fatal("the other window is not shown")
			}
			leave(r, opened.id)
			r.executor.wantKept(t, 0)
			until.True(t, "nobody is attached", func() bool { return r.computer.Show("work:", "#{session_attached}") == "0" })
			wantRunning(t, shells)
			if left := r.list(); len(left) != 1 || left[0].ID != listed.ID {
				t.Fatalf("after its terminal the sessions are %+v", left)
			}
		})
	}
}

func (r *tmuxRig) sitDown(name string) {
	r.t.Helper()
	server := tmux.Named(r.computer.Name)
	sessions, err := server.List(r.t.Context())
	if err != nil {
		r.t.Fatal(err)
	}
	for _, known := range sessions {
		if known.Name != name {
			continue
		}
		plan, err := r.executor.prepareTmux(r.t.Context(), known, "", false)
		if err != nil {
			r.t.Fatal(err)
		}
		desk, err := startDirect(plan, size{columns: 150, rows: 50})
		if err != nil {
			r.t.Fatal(err)
		}
		r.t.Cleanup(func() {
			desk.end()
			desk.wait()
			desk.close()
		})
		go func() {
			buffer := make([]byte, readSize)
			for {
				if _, err := desk.read(buffer); err != nil {
					return
				}
			}
		}()
		r.waitForWidth(name+":", "150")
		return
	}
	r.t.Fatalf("there is no session %q", name)
}

func TestAPhoneDoesNotShrinkTheWindowAtTheDesk(t *testing.T) {
	t.Parallel()
	r := newTmuxRig(t)
	r.computer.Session("work", "/bin/sh")
	r.sitDown("work")
	listed := r.only()
	if listed.Attached != 1 {
		t.Fatalf("%d others are attached, want the desk", listed.Attached)
	}
	opened, view := r.attach(nodelink.TmuxAttach{SessionID: listed.ID})
	if view.Fits || view.Others != 1 {
		t.Fatalf("beside the desk the terminal shows %+v", view)
	}
	opened.look(true)
	opened.waitFor("[work]")
	opened.enter("echo typed-$((40+2))")
	opened.waitFor("typed-42")
	if width := r.computer.Show("work:", "#{window_width}"); width != "150" {
		t.Fatalf("the window is %s columns wide", width)
	}
	if view := r.fit(opened.id, true); !view.Fits || view.Others != 1 {
		t.Fatalf("after it was asked to fit, the terminal shows %+v", view)
	}
	r.waitForWidth("work:", "60")
	if view := r.fit(opened.id, false); view.Fits {
		t.Fatalf("after the size was given back, the terminal shows %+v", view)
	}
	r.waitForWidth("work:", "150")
	r.fit(opened.id, true)
	r.waitForWidth("work:", "60")
	isWatched := false
	opened.send(nodelink.TerminalInput{Watched: &isWatched})
	r.waitForWidth("work:", "150")
	isWatched = true
	opened.send(nodelink.TerminalInput{Watched: &isWatched})
	r.waitForWidth("work:", "60")
}

func TestADeskThatComesLaterGetsItsSize(t *testing.T) {
	t.Parallel()
	r := newTmuxRig(t)
	r.computer.Session("work", "/bin/sh")
	opened, _ := r.attach(nodelink.TmuxAttach{SessionID: r.only().ID})
	opened.look(true)
	r.waitForWidth("work:", "60")
	r.sitDown("work")
	for {
		if output := opened.receive(); output.Tmux != nil && output.Tmux.Others == 1 && !output.Tmux.Fits {
			break
		}
	}
	opened.enter("echo typed-$((40+2))")
	opened.waitFor("typed-42")
	if width := r.computer.Show("work:", "#{window_width}"); width != "150" {
		t.Fatalf("typing on the phone made the window %s columns wide", width)
	}
}

func (r *tmuxRig) replaceTmux(beforeAttaching string, answer func(program, folder string) string) (folder string) {
	r.t.Helper()
	program, _, err := r.executor.tmux.Attach(r.t.Context(), tmux.Session{ID: "1-1-1"}, "", false)
	if err != nil {
		r.t.Fatal(err)
	}
	folder = r.t.TempDir()
	script := "#!/bin/sh\ncase \"$*\" in *attach-session*) " + beforeAttaching + "exec " + program + " \"$@\";; esac\n" + answer(program, folder) + "\n"
	if err := executabletest.WriteFile(filepath.Join(folder, "tmux"), []byte(script), 0o700); err != nil {
		r.t.Fatal(err)
	}
	r.t.Setenv("PATH", folder+string(os.PathListSeparator)+os.Getenv("PATH"))
	return folder
}

func TestAnOldTmuxAsksBeforeItShrinksAWindow(t *testing.T) {
	r := newTmuxRig(t)
	r.computer.Session("work", "/bin/sh")
	r.sitDown("work")
	version := r.computer.Run("display-message", "-p", "#{version}")
	r.replaceTmux("", func(program, _ string) string {
		return program + " \"$@\" | sed 's/" + regexp.QuoteMeta(version) + "/3.1c/'"
	})
	id := r.only().ID
	if _, _, err := r.try(nodelink.TmuxAttach{SessionID: id}); !nodelink.HasCode(err, nodelink.CodeWouldResize) {
		t.Fatalf("an old tmux answers %v", err)
	}
	if _, view := r.attach(nodelink.TmuxAttach{SessionID: id, Fits: true}); !view.Fits || view.Others != 1 {
		t.Fatalf("after a yes the terminal shows %+v", view)
	}
	r.waitForWidth("work:", "60")
}

func TestATmuxSessionEndsWhenItIsAsked(t *testing.T) {
	t.Parallel()
	r := newTmuxRig(t)
	r.computer.Session("one", "/bin/sh")
	id := r.only().ID
	r.computer.Session("two", "/bin/sh")
	ending, staying := r.shell("one:"), r.shell("two:")
	opened, _ := r.attach(nodelink.TmuxAttach{SessionID: id})
	opened.look(true)
	if err := r.hub.Call(t.Context(), nodelink.MethodTmuxEnd, nodelink.TmuxEnd{SessionID: id}, nil); err != nil {
		t.Fatal(err)
	}
	wantGone(t, ending)
	wantRunning(t, staying)
	if code, err := opened.finish(); err != nil || code != 0 {
		t.Errorf("the terminal ends with %d, %v", code, err)
	}
	if err := r.hub.Call(t.Context(), nodelink.MethodTmuxEnd, nodelink.TmuxEnd{SessionID: id}, nil); !nodelink.HasCode(err, nodelink.CodeNotFound) {
		t.Errorf("ending it again answers %v", err)
	}
}

func TestWhatIsGoneCannotBeAttached(t *testing.T) {
	t.Parallel()
	r := newTmuxRig(t)
	if listed := r.list(); len(listed) != 0 {
		t.Fatalf("without a server these are listed: %+v", listed)
	}
	r.computer.Session("work", "/bin/sh")
	id := r.only().ID
	for what, request := range map[string]nodelink.TmuxAttach{
		"another server": {SessionID: "1-1-0"},
		"no session":     {SessionID: strings.TrimSuffix(id, "0") + "9"},
		"a name":         {SessionID: "work"},
		"no window":      {SessionID: id, WindowID: "99"},
		"a command":      {SessionID: id, WindowID: "0; kill-server"},
	} {
		if _, _, err := r.try(request); !nodelink.HasCode(err, nodelink.CodeNotFound) {
			t.Errorf("%s: %v", what, err)
		}
	}
	r.executor.wantKept(t, 0)
}

func TestOnlyATerminalOfTmuxIsFitted(t *testing.T) {
	t.Parallel()
	r := newTmuxRig(t)
	opened := r.keep(t, "sleep 1000")
	err := r.hub.Call(t.Context(), nodelink.MethodTmuxChange, nodelink.TmuxChange{TerminalID: opened.id}, nil)
	if !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Errorf("a shell answers %v", err)
	}
}

func TestATmuxThatDoesNotAnswerIsNotAnEmptyComputer(t *testing.T) {
	r := newTmuxRig(t)
	r.computer.Session("work", "/bin/sh")
	folder := r.replaceTmux("", func(program, folder string) string {
		return "[ -e '" + folder + "/silent' ] && { trap '' PIPE; head -c 5000000 /dev/zero; exit 0; }\nexec " + program + " \"$@\""
	})
	opened, _ := r.attach(nodelink.TmuxAttach{SessionID: r.only().ID})
	if err := os.WriteFile(filepath.Join(folder, "silent"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	fits := true
	for method, request := range map[string]any{
		nodelink.MethodTmuxList:   struct{}{},
		nodelink.MethodTmuxChange: nodelink.TmuxChange{TerminalID: opened.id, Fits: &fits},
		nodelink.MethodTmuxEnd:    nodelink.TmuxEnd{SessionID: "1-1-0"},
	} {
		if err := r.hub.Call(t.Context(), method, request, nil); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
			t.Errorf("%s answers %v", method, err)
		}
	}
}

func TestAChangeWaitsUntilTheTerminalHasArrived(t *testing.T) {
	r := newTmuxRig(t)
	r.computer.Session("work", "/bin/sh")
	r.replaceTmux("sleep 0.5; ", func(program, _ string) string { return "exec " + program + " \"$@\"" })
	opened, _ := r.attach(nodelink.TmuxAttach{SessionID: r.only().ID})
	if view := r.fit(opened.id, true); !view.Fits || view.Others != 0 {
		t.Fatalf("right after it was opened the terminal shows %+v", view)
	}
	r.waitForWidth("work:", "60")
}
