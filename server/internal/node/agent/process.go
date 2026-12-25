package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/node/throttle"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	stopGrace    = 5 * time.Second
	drainTimeout = 5 * time.Second
	drainLimit   = 1 << 20
	readSize     = 32 << 10

	lineLimit   = 16 << 20
	tailLimit   = 4 << 10
	queueLength = 256
)

type processOptions struct {
	program     string
	arguments   []string
	directory   string
	environment []string
	sessionID   string
	receive     func(line []byte)
	skipped     func()
	remember    func(processes map[int]int64)
	enter       func(process int) *throttle.Place
}

type process struct {
	command *exec.Cmd
	tree    *processes.Tree
	place   *throttle.Place
	output  *os.File
	drained chan struct{}
	leaving atomic.Bool
	queue   chan []byte
	errors  *tail
	exited  chan struct{}
	failure error
	once    sync.Once
	mutex   sync.Mutex
	closed  bool
}

func startProcess(ctx context.Context, options processOptions) (*process, error) {
	command, err := commandFor(context.WithoutCancel(ctx), options.program, options.arguments)
	if err != nil {
		return nil, err
	}
	command.Dir = options.directory
	command.Env = slices.Concat(options.environment, []string{processes.Mark(options.sessionID)})
	command.WaitDelay = drainTimeout
	output, agentOutput, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("connect the agent's output: %w", err)
	}
	started := &process{
		command: command,
		output:  output,
		drained: make(chan struct{}),
		queue:   make(chan []byte, queueLength),
		errors:  &tail{},
		exited:  make(chan struct{}),
	}
	command.Stdout = agentOutput
	command.Stderr = started.errors
	input, err := command.StdinPipe()
	if err != nil {
		return nil, errors.Join(fmt.Errorf("connect the agent's input: %w", err), output.Close(), agentOutput.Close())
	}
	processes.Prepare(command)
	err = command.Start()
	_ = agentOutput.Close()
	if err != nil {
		return nil, errors.Join(fmt.Errorf("start the agent: %w", err), output.Close())
	}
	started.place = options.enter(command.Process.Pid)
	started.tree, err = processes.Follow(command, options.sessionID, options.remember)
	if err != nil {
		started.place.Leave()
		return nil, errors.Join(fmt.Errorf("follow the agent's processes: %w", err), command.Process.Kill(), command.Wait(), output.Close())
	}
	started.place.Follow(started.tree)
	go started.feed(input)
	go started.read(&lines{receive: options.receive, skipped: options.skipped})
	go func() {
		started.failure = command.Wait()
		close(started.exited)
	}()
	return started, nil
}

func (p *process) feed(input io.WriteCloser) {
	defer func() { _ = input.Close() }()
	for line := range p.queue {
		if _, err := input.Write(line); err != nil {
			break
		}
	}
	for range p.queue {
		continue
	}
}

func (p *process) read(received io.Writer) {
	defer close(p.drained)
	defer func() { _ = p.output.Close() }()
	buffer := make([]byte, readSize)
	for left := drainLimit; left > 0; {
		if p.leaving.Load() {
			_ = p.output.SetReadDeadline(time.Now().Add(drainTimeout))
			left -= readSize
		}
		count, err := p.output.Read(buffer)
		_, _ = received.Write(buffer[:count])
		if err != nil {
			return
		}
	}
}

func (p *process) drain() {
	p.leaving.Store(true)
	_ = p.output.SetReadDeadline(time.Now().Add(drainTimeout))
	<-p.drained
}

func (p *process) write(message any) error {
	encoded, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("encode a message for the agent: %w", err)
	}
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.closed {
		return nodelink.Errorf(nodelink.CodeNotFound, "the agent is not running")
	}
	select {
	case p.queue <- append(encoded, '\n'):
		return nil
	default:
		return nodelink.Errorf(nodelink.CodeUnavailable, "the agent does not read its messages")
	}
}

func (p *process) closeInput() {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if !p.closed {
		p.closed = true
		close(p.queue)
	}
}

func (p *process) stop() {
	p.once.Do(func() {
		p.closeInput()
		p.place.Leave()
		p.tree.Look()
		if !p.hasExited() {
			p.tree.Terminate()
		}
		select {
		case <-p.exited:
		case <-time.After(stopGrace):
		}
		p.tree.Kill()
	})
	<-p.exited
	p.tree.Close()
}

func (p *process) hasExited() bool {
	select {
	case <-p.exited:
		return true
	default:
		return false
	}
}

type lines struct {
	receive  func(line []byte)
	skipped  func()
	partial  []byte
	skipping bool
}

func (l *lines) Write(received []byte) (int, error) {
	for start := 0; start < len(received); {
		end := start
		for end < len(received) && received[end] != '\n' {
			end++
		}
		l.collect(received[start:end])
		if end < len(received) {
			l.finish()
		}
		start = end + 1
	}
	return len(received), nil
}

func (l *lines) collect(part []byte) {
	if l.skipping || len(l.partial)+len(part) > lineLimit {
		l.partial = nil
		l.skipping = true
		return
	}
	l.partial = append(l.partial, part...)
}

func (l *lines) finish() {
	line := l.partial
	l.partial = nil
	if l.skipping {
		l.skipping = false
		l.skipped()
		return
	}
	if len(line) > 0 {
		l.receive(line)
	}
}

type tail struct {
	mutex sync.Mutex
	kept  []byte
}

func (t *tail) Write(received []byte) (int, error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.kept = append(t.kept, received...)
	if extra := len(t.kept) - tailLimit; extra > 0 {
		t.kept = append([]byte(nil), t.kept[extra:]...)
	}
	return len(received), nil
}

func (t *tail) text() string {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return string(t.kept)
}
