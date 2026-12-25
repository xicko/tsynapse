//go:build darwin || linux

package terminal

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/sys/unix"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/tmux"
	"github.com/xicko/tsynapse/server/internal/node/tmux/tmuxtest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	patience     = 20 * time.Second
	shellSwitch  = "TERMINAL_TEST_SHELL"
	shellAnswer  = 7
	probedSecret = "TSYN_PROBE"

	ignoringSwitch = "TERMINAL_TEST_IGNORING"
)

func TestMain(m *testing.M) {
	tmuxtest.Intercept()
	if len(os.Args) > 1 && os.Args[1] == tmux.LauncherCommand {
		fmt.Fprintln(os.Stderr, tmux.BecomeShell(os.Args[2:]))
		os.Exit(1)
	}
	if hub := os.Getenv(nodeSwitch); hub != "" {
		runTestNode(hub, os.Getenv(nodeFolder))
	}
	if os.Getenv(shellSwitch) == "" {
		os.Exit(m.Run())
	}
	time.Sleep(100 * time.Millisecond)
	directory, _ := os.Getwd()
	fmt.Printf("name=%s\ndirectory=%s\nterm=%s\nshell=%s\nprobe=%q\n",
		os.Args[0], directory, os.Getenv("TERM"), os.Getenv("SHELL"), os.Getenv(probedSecret))
	os.Exit(shellAnswer)
}

type link struct {
	hub  *nodelink.Peer
	node *websocket.Conn
}

func connect(t *testing.T, settings config.Node) *link {
	t.Helper()
	return linkTo(t, New(settings, slog.New(slog.DiscardHandler)).Handlers(nil))
}

type testLog struct {
	t     *testing.T
	mutex sync.Mutex
	ended bool
}

func (l *testLog) Write(line []byte) (int, error) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if !l.ended {
		l.t.Log(strings.TrimSpace(string(line)))
	}
	return len(line), nil
}

func newTestLogger(t *testing.T) *slog.Logger {
	t.Helper()
	log := &testLog{t: t}
	t.Cleanup(func() {
		log.mutex.Lock()
		defer log.mutex.Unlock()
		log.ended = true
	})
	return slog.New(slog.NewTextHandler(log, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

func startHub(t *testing.T) (address string, hubs chan *nodelink.Peer) {
	t.Helper()
	logger := newTestLogger(t)
	hubs = make(chan *nodelink.Peer, 1)
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			t.Error(err)
			return
		}
		hub := nodelink.NewPeer(connection, "h", nil, logger)
		hubs <- hub
		_ = hub.Run(request.Context())
	}))
	t.Cleanup(server.Close)
	return strings.Replace(server.URL, "http", "ws", 1), hubs
}

func linkTo(t *testing.T, handlers map[string]nodelink.Handler) *link {
	t.Helper()
	address, hubs := startHub(t)
	connection, _, err := websocket.Dial(t.Context(), address, nil)
	if err != nil {
		t.Fatal(err)
	}
	node := nodelink.NewPeer(connection, "n", handlers, newTestLogger(t))
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_ = node.Run(ctx)
	}()
	t.Cleanup(func() {
		cancel()
		<-finished
	})
	return &link{hub: <-hubs, node: connection}
}

type terminal struct {
	t      *testing.T
	stream *nodelink.Stream
	shown  bytes.Buffer
}

func (l *link) open(t *testing.T, request nodelink.TerminalOpen) *terminal {
	t.Helper()
	if request.Columns == 0 {
		request.Columns, request.Rows = 80, 24
	}
	stream, err := l.hub.Open(t.Context(), nodelink.MethodTerminalOpen, request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stream.Close)
	opened := &terminal{t: t, stream: stream}
	if started := opened.receive(); len(started.Data) != 0 {
		t.Fatalf("the first frame carries %q, want an empty one", started.Data)
	}
	return opened
}

func (l *link) script(t *testing.T, script string) *terminal {
	t.Helper()
	return l.open(t, nodelink.TerminalOpen{Command: []string{"/bin/sh", "-c", script}})
}

func (o *terminal) receive() nodelink.TerminalOutput {
	o.t.Helper()
	ctx, cancel := context.WithTimeout(o.t.Context(), patience)
	defer cancel()
	var output nodelink.TerminalOutput
	if err := o.stream.Receive(ctx, &output); err != nil {
		o.t.Fatalf("receive output: %v, shown so far %q", err, tail(o.shown.String()))
	}
	if len(output.Data) > nodelink.TerminalFrameSize {
		o.t.Fatalf("a frame carries %d bytes, want at most %d", len(output.Data), nodelink.TerminalFrameSize)
	}
	return output
}

func (o *terminal) send(input nodelink.TerminalInput) {
	o.t.Helper()
	if err := o.stream.Send(o.t.Context(), input); err != nil {
		o.t.Fatal(err)
	}
}

func (o *terminal) enter(line string) {
	o.t.Helper()
	o.send(nodelink.TerminalInput{Data: []byte(line + "\n")})
}

func (o *terminal) show() {
	o.t.Helper()
	output := o.receive()
	o.shown.Write(output.Data)
	if len(output.Data) > 0 {
		o.send(nodelink.TerminalInput{Acknowledged: 1})
	}
}

func (o *terminal) waitFor(text string) {
	o.t.Helper()
	for !strings.Contains(o.shown.String(), text) {
		o.show()
	}
}

func (o *terminal) finish() (int, error) {
	o.t.Helper()
	ctx, cancel := context.WithTimeout(o.t.Context(), patience)
	defer cancel()
	for {
		var output nodelink.TerminalOutput
		err := o.stream.Receive(ctx, &output)
		if errors.Is(err, context.DeadlineExceeded) {
			o.t.Fatalf("the terminal never ended, shown so far %q", tail(o.shown.String()))
		}
		if err != nil {
			break
		}
		o.shown.Write(output.Data)
		if len(output.Data) > 0 {
			_ = o.stream.Send(ctx, nodelink.TerminalInput{Acknowledged: 1})
		}
	}
	var exit nodelink.TerminalExit
	err := o.stream.Result(ctx, &exit)
	return exit.ExitCode, err
}

func (o *terminal) processes(label string, count int) []int {
	o.t.Helper()
	o.waitFor(label + "=done")
	var processes []int
	for line := range strings.Lines(o.shown.String()) {
		value, found := strings.CutPrefix(strings.TrimSpace(line), label+"=")
		if process, err := strconv.Atoi(value); found && err == nil {
			processes = append(processes, process)
		}
	}
	if len(processes) != count {
		o.t.Fatalf("found processes %v, want %d of them, in %q", processes, count, o.shown.String())
	}
	return processes
}

func wantRunning(t *testing.T, processes []int) {
	t.Helper()
	for _, process := range processes {
		if err := unix.Kill(process, 0); err != nil {
			t.Fatalf("process %d is not running: %v", process, err)
		}
	}
}

func wantGone(t *testing.T, processes []int) {
	t.Helper()
	deadline := time.Now().Add(patience)
	for _, process := range processes {
		for !errors.Is(unix.Kill(process, 0), unix.ESRCH) {
			if time.Now().After(deadline) {
				t.Fatalf("process %d is still running", process)
			}
			time.Sleep(checkInterval)
		}
	}
}

func wantSame(t *testing.T, got, want string) {
	t.Helper()
	if got == want {
		return
	}
	at := 0
	for at < min(len(got), len(want)) && got[at] == want[at] {
		at++
	}
	t.Fatalf("got %d bytes, want %d; they differ at %d, where %q follows %q",
		len(got), len(want), at, got[at:min(len(got), at+80)], got[max(0, at-40):at])
}

func tail(text string) string {
	return text[max(0, len(text)-400):]
}

const mostNeverRead = 64 << 10

const redrawn = "\x1bc"

var (
	numberInALine = regexp.MustCompile(`\d{5,}`)
	erasedLine    = regexp.MustCompile(`[^\n]*\r\x1b\[K`)
	anySequence   = regexp.MustCompile(`\x1b(\[[0-9;?]*[@-~]|[()].|[=>])`)
)

func wantAll(t *testing.T, executor *Executor, got, want string, inTime, last int) {
	t.Helper()
	if executor.keeper == nil || got == want {
		wantSame(t, got, want)
		return
	}
	untilTheGap, afterGaps, _ := strings.Cut(got, redrawn)
	untilTheGap = wholeLinesOn(untilTheGap)
	if !strings.HasPrefix(want, untilTheGap) {
		t.Fatalf("the output is wrong before the screen was drawn again, at the end %q", tail(untilTheGap))
	}
	if len(untilTheGap) < inTime-len(strconv.Itoa(last)) {
		t.Fatalf("only %d bytes are right, and %d arrived before the reader was slow", len(untilTheGap), inTime)
	}
	for drawn := range strings.SplitSeq(afterGaps, redrawn) {
		wantNoOtherGap(t, wholeLinesOn(drawn))
	}
	wantAlmostTheEnd(t, got, last, len(strconv.Itoa(last))+len("\r\n"))
}

func wholeLinesOn(drawn string) string {
	shown := anySequence.ReplaceAllString(erasedLine.ReplaceAllString(drawn, ""), "")
	shown = strings.ReplaceAll(shown, "\r\r\n", "\r\n")
	return shown[:strings.LastIndexByte(shown, '\n')+1]
}

func wantNoOtherGap(t *testing.T, afterTheGap string) {
	t.Helper()
	before := 0
	for place, printed := range numberInALine.FindAllString(afterTheGap, -1) {
		number, err := strconv.Atoi(printed)
		if err != nil {
			t.Fatal(err)
		}
		if place > 1 && number != before+1 {
			t.Fatalf("%d comes after %d", number, before)
		}
		before = number
	}
}

func wantAlmostTheEnd(t *testing.T, got string, last, width int) {
	t.Helper()
	shown := -1
	for _, number := range numberInALine.FindAllString(got, -1) {
		if number, err := strconv.Atoi(number); err == nil {
			shown = max(shown, number)
		}
	}
	if missing := (last - shown) * width; missing > 0 && (runtime.GOOS != "linux" || missing > mostNeverRead) {
		t.Fatalf("%d bytes are missing after %q", missing, tail(got))
	}
}
