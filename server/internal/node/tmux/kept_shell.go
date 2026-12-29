package tmux

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const (
	mostTypedAtOnce = 512
	mostReturns     = 3
	steadyAfter     = time.Minute
	unknownExit     = -1
	startOver       = "\x1bc"

	fillsAPipe = 16 << 10
	quietAfter = 100 * time.Millisecond
	release    = "display-message -p ''"
)

type KeptShell struct {
	keeper    *Keeper
	name      string
	leader    int
	questions questions
	shown     *io.PipeReader
	show      *io.PipeWriter
	over      chan struct{}
	last      condition
	exit      int
	tail      []byte

	mutex   sync.Mutex
	client  *control
	hasLeft bool
}

func newKeptShell(keeper *Keeper, name string, leader int, running version, client *control) *KeptShell {
	shown, show := io.Pipe()
	opened := &KeptShell{keeper: keeper, name: name, leader: leader, shown: shown, show: show, over: make(chan struct{}), client: client}
	opened.questions = questions{answeredBy: running, changed: func(mode string, isOn bool) {
		value := "0"
		if isOn {
			value = "1"
		}
		opened.note("@"+mode, value)
	}}
	return opened
}

func (s *KeptShell) Leader() int {
	return s.leader
}

func (s *KeptShell) Read(buffer []byte) (int, error) {
	return s.shown.Read(buffer)
}

func (s *KeptShell) Type(input []byte) {
	for len(input) > 0 {
		next := input[:min(len(input), mostTypedAtOnce)]
		input = input[len(next):]
		s.tell("send-keys -t " + exactly(s.name) + " -H" + hexadecimal(next))
	}
}

func (s *KeptShell) Resize(columns, rows uint16) {
	s.tell(fmt.Sprintf("refresh-client -C %dx%d", columns, rows))
}

func (s *KeptShell) RememberLeft(left time.Time) {
	s.note(leftNote, strconv.FormatInt(left.Unix(), 10))
}

func (s *KeptShell) Wait() int {
	<-s.over
	return s.exit
}

func (s *KeptShell) HasExited() bool {
	select {
	case <-s.over:
		return s.last == hasExited
	default:
		return false
	}
}

func (s *KeptShell) Forget(ctx context.Context) {
	s.keeper.Forget(ctx, s.name)
	s.leave()
}

func (s *KeptShell) Close() {
	s.leave()
	_ = s.shown.Close()
	<-s.over
}

func (s *KeptShell) leave() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if !s.hasLeft {
		s.hasLeft = true
		s.client.leave()
	}
}

func (s *KeptShell) current() *control {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.client
}

func (s *KeptShell) use(client *control) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.client = client
	if s.hasLeft {
		client.leave()
	}
}

func (s *KeptShell) isLeft() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.hasLeft
}

func (s *KeptShell) tell(command string) {
	s.current().tell(command)
}

func (s *KeptShell) note(name, value string) {
	s.tell("set-option -t " + exactly(s.name) + " " + name + " " + quoted(value))
}

func (s *KeptShell) pump() {
	defer close(s.over)
	go s.watch()
	for returns := 0; ; returns++ {
		began := time.Now()
		s.forward(s.current())
		if clock.AwakeSince(began) >= steadyAfter {
			returns = 0
		}
		s.last, s.exit = s.keeper.lookAt(s.name)
		if s.last != isAlive || returns == mostReturns || !s.comeBack() {
			break
		}
	}
	s.print(s.questions.rest())
	if s.last == hasExited && !s.isLeft() {
		s.showEnd()
	}
	_ = s.show.Close()
}

func (s *KeptShell) showEnd() {
	client, shown, err := s.keeper.attach(context.Background(), s.name)
	if err != nil {
		return
	}
	client.leave()
	client.wait()
	s.print(shown.after(s.tail))
}

func (s *KeptShell) print(output []byte) {
	if len(output) == 0 {
		return
	}
	s.tail = append(s.tail, output...)
	s.tail = s.tail[max(0, len(s.tail)-tailLength):]
	_, _ = s.show.Write(output)
}

func (s *KeptShell) forward(from *control) {
	defer from.wait()
	quiet := time.AfterFunc(quietAfter, func() { from.tell(release) })
	quiet.Stop()
	defer quiet.Stop()
	flowed := 0
	for {
		output, err := from.output()
		if wasReleased := !quiet.Stop() && flowed >= fillsAPipe; wasReleased {
			flowed = 0
		}
		flowed += len(output)
		output = s.questions.without(output)
		if behind, ok := errors.AsType[fellBehindError](err); ok {
			output, err = s.catchUp(from, behind.pane)
		}
		if err != nil {
			return
		}
		s.print(output)
		if flowed >= fillsAPipe {
			quiet.Reset(quietAfter)
		}
	}
}

func (s *KeptShell) catchUp(from *control, pane string) ([]byte, error) {
	shown, err := from.lookAndContinue(s.name, pane)
	if err != nil {
		return nil, err
	}
	return append([]byte(startOver), s.redraw(shown)...), nil
}

func (s *KeptShell) redraw(screen paneScreen) []byte {
	s.questions.rest()
	return append(screen.redrawn(), s.questions.without(screen.cut)...)
}

func (s *KeptShell) comeBack() bool {
	if s.isLeft() {
		return false
	}
	client, shown, err := s.keeper.attach(context.Background(), s.name)
	if err != nil {
		return false
	}
	s.use(client)
	if shown.state.is("pane_dead") {
		client.leave()
	}
	s.print(append([]byte(startOver), s.redraw(shown)...))
	return true
}
