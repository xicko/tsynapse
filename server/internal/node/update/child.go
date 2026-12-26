package update

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	TrialOption = "--trial"

	wordLinked   = "linked"
	wordUnlinked = "unlinked"
	wordLeave    = "leave"

	longestWords = 8 << 10
	busyPause    = 200 * time.Millisecond
	busyTries    = 10
	pipePatience = 5 * time.Second
)

type child struct {
	input  io.WriteCloser
	links  chan bool
	ended  chan struct{}
	kill   context.CancelFunc
	errors *lastWords
	state  error
}

func newCommand(ctx context.Context, program string, arguments ...string) *exec.Cmd {
	command := exec.CommandContext(ctx, program)
	command.Args = append(command.Args, arguments...)
	command.WaitDelay = pipePatience
	return command
}

func onceWritten[Result any](run func() (Result, error)) (Result, error) {
	for tries := 1; ; tries++ {
		result, err := run()
		if err == nil || tries == busyTries || !errors.Is(err, syscall.ETXTBSY) {
			return result, err
		}
		time.Sleep(busyPause)
	}
}

func start(ctx context.Context, program string, arguments []string) (*child, error) {
	return onceWritten(func() (*child, error) { return startOnce(ctx, program, arguments) })
}

func startOnce(ctx context.Context, program string, arguments []string) (*child, error) {
	life, kill := context.WithCancel(context.WithoutCancel(ctx))
	command := newCommand(life, program, arguments...)
	started := &child{links: make(chan bool, 1), ended: make(chan struct{}), kill: kill, errors: &lastWords{}}
	command.Stdout = &wordReader{hear: started.hear}
	command.Stderr = started.errors
	input, err := command.StdinPipe()
	if err == nil {
		err = command.Start()
	}
	if err != nil {
		kill()
		return nil, fmt.Errorf("the new version does not start: %w", err)
	}
	started.input = input
	go func() {
		defer close(started.ended)
		started.state = command.Wait()
	}()
	return started, nil
}

func (c *child) hear(word string) {
	if word != wordLinked && word != wordUnlinked {
		return
	}
	select {
	case <-c.links:
	default:
	}
	c.links <- word == wordLinked
}

func (c *child) hasNews() bool {
	select {
	case <-c.ended:
		return true
	default:
		return len(c.links) > 0
	}
}

func (c *child) mayLeave() {
	_, _ = io.WriteString(c.input, wordLeave+"\n")
}

func (c *child) stop(patience time.Duration) {
	_ = c.input.Close()
	select {
	case <-c.ended:
	case <-time.After(patience):
	}
	c.kill()
	<-c.ended
}

func (c *child) lastWords() string {
	words := c.errors.text()
	switch {
	case words != "":
		return words
	case c.state != nil:
		return c.state.Error()
	default:
		return "it said nothing"
	}
}

type wordReader struct {
	hear func(word string)
	rest []byte
}

func (r *wordReader) Write(content []byte) (int, error) {
	r.rest = append(r.rest, content...)
	for {
		line, after, isWhole := bytes.Cut(r.rest, []byte("\n"))
		if !isWhole {
			break
		}
		r.hear(strings.TrimSpace(string(line)))
		r.rest = after
	}
	if len(r.rest) > longestWords {
		r.rest = nil
	}
	return len(content), nil
}

type lastWords struct {
	mutex sync.Mutex
	first []byte
	last  []byte
}

func (w *lastWords) Write(content []byte) (int, error) {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	if room := longestWords - len(w.first); room > 0 {
		w.first = append(w.first, content[:min(room, len(content))]...)
	}
	w.last = append(w.last, content...)
	if extra := len(w.last) - longestWords; extra > 0 {
		w.last = bytes.Clone(w.last[extra:])
	}
	return len(content), nil
}

func (w *lastWords) text() string {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	for line := range strings.Lines(string(w.first)) {
		if strings.HasPrefix(line, "panic: ") || strings.HasPrefix(line, "fatal error: ") {
			return short(line)
		}
	}
	lines := strings.Split(strings.TrimSpace(string(w.last)), "\n")
	return short(strings.TrimPrefix(lines[len(lines)-1], "tsyn: "))
}
