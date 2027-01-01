package install

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/bell"
	"github.com/xicko/tsynapse/server/internal/node/seat"
	"github.com/xicko/tsynapse/server/internal/until"
)

type busyNode struct {
	mutex sync.Mutex
	turns [][]node.Work
	rests int
	awake chan struct{}
	leave func()
}

func (n *busyNode) now() []node.Work {
	if len(n.turns) == 0 {
		return nil
	}
	return n.turns[0]
}

func (n *busyNode) Work(node.Asker) []node.Work {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	return n.now()
}

func (n *busyNode) RestWhile(connected context.Context, _ node.Asker) []node.Work {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	work := n.now()
	for _, one := range work {
		if !one.Own {
			if len(n.turns) > 1 {
				n.turns = n.turns[1:]
			}
			return work
		}
	}
	n.rests++
	context.AfterFunc(connected, func() { close(n.awake) })
	return nil
}

type listener struct {
	io.Reader
	heard bytes.Buffer
}

func (l *listener) Write(text []byte) (int, error) { return l.heard.Write(text) }

func (l *listener) Close() error { return nil }

func (m *machine) works(t *testing.T, turns ...[]node.Work) *busyNode {
	t.Helper()
	if err := os.MkdirAll(m.folder(), folderMode); err != nil {
		t.Fatal(err)
	}
	busy := &busyNode{turns: turns, awake: make(chan struct{})}
	remove, err := bell.Hang(m.folder(), busy, nil)
	if err != nil {
		t.Fatal(err)
	}
	busy.leave = sync.OnceFunc(remove)
	t.Cleanup(busy.leave)
	return busy
}

func (m *machine) takesTheSeat(t *testing.T) {
	t.Helper()
	ctx, leave := context.WithCancel(t.Context())
	sitting, gone := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(gone)
		_ = seat.New(m.folder(), seat.Holder{Kind: seat.KindService}, slog.New(slog.DiscardHandler)).Run(ctx, func(ctx context.Context) error {
			close(sitting)
			<-ctx.Done()
			return nil
		})
	}()
	until.Received(t, sitting)
	t.Cleanup(func() { leave(); until.Received(t, gone) })
}

func (m *machine) sits(answers string) {
	somebody := &listener{Reader: strings.NewReader(answers)}
	m.person = func(io.Writer) (person, bool) { return somebody, true }
}

var (
	atWork = []node.Work{{What: "an agent at work in shop"}, {What: "2 terminals"}}
	oneAct = []node.Work{{What: "2 terminals"}}
	itself = []node.Work{{What: "the agent that runs this command", Own: true}}
)

func (m *machine) wantUntouched(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, ErrAtWork) {
		t.Fatalf("Install() = %v", err)
	}
	if _, err := os.Stat(m.program()); err == nil || len(m.commands) > 0 {
		t.Fatalf("something was changed: %q", m.commands)
	}
}

func TestAnInstallationEndsNoWorkWithoutAWord(t *testing.T) {
	for name, test := range map[string]struct {
		how     string
		answers string
		stops   bool
		rests   int
		says    []string
	}{
		"nobody can be asked":          {stops: true, says: []string{"an agent at work in shop", "2 terminals"}},
		"a script that stops":          {how: busyStop, stops: true, says: []string{"an agent at work in shop"}},
		"a script that waits":          {how: busyWait, rests: 1, says: []string{"2 terminals", "waiting.", "still waiting for 2 terminals"}},
		"a script that ends it":        {how: busyEnd, says: []string{"an agent at work in shop"}},
		"a person who waits":           {answers: "\n", rests: 1, says: []string{"waiting."}},
		"a person who ends it":         {answers: "what?\nE\n"},
		"a person who stops":           {answers: "s\n", stops: true},
		"a person who leaves":          {answers: "no\n", stops: true},
		"a person who never says it":   {answers: "a\nb\nc\nend\n", stops: true},
		"a script beside a person too": {how: busyEnd, answers: "stop\n"},
	} {
		t.Run(name, func(t *testing.T) {
			laptop := newMachine(t, "linux")
			busy := laptop.works(t, atWork, oneAct, nil)
			if test.answers != "" {
				laptop.sits(test.answers)
			}
			options := ourHub
			options.WhenBusy = test.how
			var output bytes.Buffer
			err := laptop.Install(t.Context(), options, &output)
			wantText(t, output.String(), test.says...)
			if test.stops {
				laptop.wantUntouched(t, err)
			} else if err != nil || !laptop.ran("restart") {
				t.Fatalf("Install() = %v after %q", err, laptop.commands)
			}
			if busy.rests != test.rests {
				t.Fatalf("the node rested %d times, want %d", busy.rests, test.rests)
			}
			if test.rests > 0 {
				until.Received(t, busy.awake)
			}
		})
	}
}

func TestNothingIsAskedWhenNothingWouldEnd(t *testing.T) {
	for name, work := range map[string][]node.Work{"without work": nil, "for itself": itself} {
		t.Run(name, func(t *testing.T) {
			laptop := newMachine(t, "linux")
			busy := laptop.works(t, work)
			output := laptop.mustInstall(t, ourHub)
			if strings.Contains(output, "This ends:") || strings.Contains(output, "the agent that runs this command ends with the node, too") != (name == "for itself") {
				t.Fatalf("it said:\n%s", output)
			}
			if busy.rests != 1 {
				t.Fatal("the node could begin something in between")
			}
		})
	}
}

func TestSomebodyWhoOnlyLooksHoldsNothingUp(t *testing.T) {
	laptop := newMachine(t, "linux")
	busy := laptop.works(t, []node.Work{{What: "the hub uses this computer", Brief: true}})
	if output := laptop.mustInstall(t, ourHub); strings.Contains(output, "This ends:") || busy.rests != 0 {
		t.Fatalf("the node rested %d times:\n%s", busy.rests, output)
	}
}

func TestANodeThatIsTooOldToSayWhatItDoes(t *testing.T) {
	for how, goesOn := range map[string]bool{"": false, busyWait: false, busyStop: false, busyEnd: true} {
		t.Run("when busy "+how, func(t *testing.T) {
			laptop := newMachine(t, "linux")
			laptop.takesTheSeat(t)
			options := ourHub
			options.WhenBusy = how
			var output bytes.Buffer
			err := laptop.Install(t.Context(), options, &output)
			wantText(t, output.String(), "older than this version")
			if goesOn && err != nil {
				t.Fatal(err)
			}
			if !goesOn {
				laptop.wantUntouched(t, err)
			}
			if how == "" && (!strings.Contains(err.Error(), "--when-busy end") || strings.Contains(err.Error(), "--when-busy wait")) {
				t.Fatalf("the advice is %q", err)
			}
		})
	}
}

func TestWorkIsNotEndedBecauseTheNodeDoesNotAnswerOnce(t *testing.T) {
	laptop := newMachine(t, "linux")
	before := laptop.works(t, atWork)
	laptop.takesTheSeat(t)
	var after *busyNode
	output := &heard{word: "waiting.", then: func() {
		before.leave()
		after = laptop.works(t, atWork, oneAct, nil)
	}}
	options := ourHub
	options.WhenBusy = busyWait
	if err := laptop.Install(t.Context(), options, output); err != nil {
		t.Fatal(err)
	}
	if after.rests != 1 {
		t.Fatalf("the node rested %d times, want 1. The installation said:\n%s", after.rests, output.said.String())
	}
}

func TestWhatAPowerCutLeftOfANodeHoldsNothingUp(t *testing.T) {
	for name, left := range map[string]string{"nothing": "", "half of it": `{"address":"http://127.0.0.1:1/wo`, "zeros": "\x00\x00\x00"} {
		t.Run(name, func(t *testing.T) {
			laptop := newMachine(t, "linux")
			laptop.works(t)
			if err := os.WriteFile(filepath.Join(laptop.folder(), "node.bell"), []byte(left), 0o600); err != nil {
				t.Fatal(err)
			}
			if output := laptop.mustInstall(t, ourHub); strings.Contains(output, "This ends:") {
				t.Fatalf("it said:\n%s", output)
			}
		})
	}
}

func TestWaitingCanBeGivenUp(t *testing.T) {
	laptop := newMachine(t, "linux")
	laptop.works(t, atWork)
	ctx, stop := context.WithCancel(t.Context())
	options := ourHub
	options.WhenBusy = busyWait
	output := &heard{word: "waiting.", then: stop}
	laptop.wantUntouched(t, laptop.Install(ctx, options, output))
	if _, err := os.Stat(filepath.Join(laptop.folder(), settingsName)); err == nil {
		t.Fatal("the settings were written")
	}
}

func TestRemovingTheNodeEndsNoWorkWithoutAWord(t *testing.T) {
	for name, test := range map[string]struct {
		how     string
		answers string
		work    []node.Work
		inTmux  int
		stops   bool
		says    []string
	}{
		"nobody can be asked":         {work: atWork, stops: true, says: []string{"removing the node ends:", "an agent at work in shop", "2 terminals"}},
		"a script that stops":         {how: busyStop, work: oneAct, stops: true},
		"a script that ends it":       {how: busyEnd, work: atWork, says: []string{"an agent at work in shop"}},
		"a person who ends it":        {answers: "end\n", work: atWork},
		"a person who only confirms":  {answers: "\n", work: atWork, stops: true},
		"terminals that would go on":  {inTmux: 2, stops: true, says: []string{"2 terminals in tmux"}},
		"one that would go on":        {inTmux: 1, answers: "e\n", says: []string{"a terminal in tmux"}},
		"the agent that runs it":      {work: itself, says: []string{"the agent that runs this command ends with the node, too"}},
		"a hub that only looks at it": {work: []node.Work{{What: "the hub uses this computer", Brief: true}}},
		"nothing at work":             {},
	} {
		t.Run(name, func(t *testing.T) {
			laptop := newMachine(t, "linux")
			laptop.mustInstall(t, ourHub)
			laptop.works(t, test.work)
			laptop.inTmux = test.inTmux
			if test.answers != "" {
				laptop.sits(test.answers)
			}
			output, err := laptop.uninstall(t, test.how)
			wantText(t, output, test.says...)
			_, missing := os.Stat(laptop.program())
			if isThere := missing == nil; errors.Is(err, ErrAtWork) != test.stops || isThere != test.stops {
				t.Fatalf("Uninstall() = %v, and the program is there: %t\n%s", err, isThere, output)
			}
			if test.stops && len(laptop.commands) > 0 {
				t.Fatalf("something was changed: %q", laptop.commands)
			}
		})
	}
}

func TestTheNodeStaysWhenItIsNotKnownWhatWouldEnd(t *testing.T) {
	for name, hide := range map[string]func(t *testing.T, laptop *machine) (reason string){
		"the terminals in tmux": func(_ *testing.T, laptop *machine) string {
			laptop.tmuxFails = errors.New("tmux does not answer")
			return laptop.tmuxFails.Error()
		},
		"the program": func(t *testing.T, laptop *machine) string {
			folder := filepath.Dir(laptop.program())
			if err := errors.Join(os.Rename(folder, folder+".away"), os.WriteFile(folder, nil, 0o600)); err != nil {
				t.Fatal(err)
			}
			return "look for the installed node"
		},
	} {
		t.Run(name, func(t *testing.T) {
			laptop := newMachine(t, "linux")
			laptop.mustInstall(t, ourHub)
			reason := hide(t, laptop)
			output, err := laptop.uninstall(t, "")
			if !errors.Is(err, ErrAtWork) || !strings.Contains(err.Error(), reason) || len(laptop.commands) > 0 {
				t.Fatalf("Uninstall() = %v after %q\n%s", err, laptop.commands, output)
			}
			output, err = laptop.uninstall(t, busyEnd)
			wantText(t, output, "it is not known what else ends", reason)
			if errors.Is(err, ErrAtWork) || len(laptop.commands) == 0 {
				t.Fatalf("Uninstall() = %v after %q", err, laptop.commands)
			}
		})
	}
}

func TestWorkOfAnotherNodeIsNotAskedAbout(t *testing.T) {
	laptop := newMachine(t, "linux")
	laptop.works(t, atWork)
	if output := laptop.mustUninstall(t); strings.Contains(output, "removing the node ends:") {
		t.Fatalf("it said:\n%s", output)
	}
}

type heard struct {
	word string
	then func()
	said bytes.Buffer
}

func (h *heard) Write(text []byte) (int, error) {
	if strings.Contains(string(text), h.word) {
		h.then()
	}
	return h.said.Write(text)
}

func TestOnlyKnownWaysAreTaken(t *testing.T) {
	laptop := newMachine(t, "linux")
	options := ourHub
	options.WhenBusy = "kill"
	if err := laptop.Install(t.Context(), options, io.Discard); !errors.Is(err, errWhenBusy) {
		t.Fatalf("Install() = %v", err)
	}
}
