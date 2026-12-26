//go:build unix

package screentest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const patience = 10 * time.Second

var (
	runName   = regexp.MustCompile(`scid=([0-9a-f]{8}) `)
	jarLength = regexp.MustCompile(`head -c (\d+) `)
)

type Phone struct {
	Program string

	t      *testing.T
	starts string
	runs   chan *Run

	mutex       sync.Mutex
	known       map[string]*Run
	wakefulness string
	connect     string
	refusal     bool
	asked       []string
}

func New(t *testing.T) *Phone {
	t.Helper()
	_, source, _, found := runtime.Caller(0)
	if !found {
		t.Fatal("find the fake adb")
	}
	folder, err := folderForSockets()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(folder) })
	phone := &Phone{
		Program:     filepath.Join(folder, "adb"),
		t:           t,
		starts:      filepath.Join(folder, "starts"),
		runs:        make(chan *Run, 16),
		known:       map[string]*Run{},
		wakefulness: "Awake",
	}
	if err := os.Symlink(filepath.Join(filepath.Dir(source), "fake", "adb.sh"), phone.Program); err != nil {
		t.Fatal(err)
	}
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", filepath.Join(folder, "phone.sock"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	go phone.accept(listener)
	return phone
}

func folderForSockets() (string, error) {
	return os.MkdirTemp("", "phone-")
}

func (p *Phone) Sleeps() {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.wakefulness = "Asleep"
}

func (p *Phone) AnswerConnect(answer string) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.connect = answer
}

func (p *Phone) RefusePictures(isRefused bool) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.refusal = isRefused
}

func (p *Phone) Next() *Run {
	p.t.Helper()
	select {
	case started := <-p.runs:
		return started
	case <-time.After(patience):
		p.t.Fatal("the phone was not asked to show its screen")
		return nil
	}
}

func (p *Phone) IsLeftAlone() bool {
	select {
	case started := <-p.runs:
		p.runs <- started
		return false
	case <-time.After(300 * time.Millisecond):
		return true
	}
}

func (p *Phone) Servers() []string {
	p.t.Helper()
	content, err := os.ReadFile(p.starts)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		p.t.Fatal(err)
	}
	return strings.Fields(string(content))
}

func (p *Phone) Asked() []string {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return slices.Compact(slices.Clone(p.asked))
}

func (p *Phone) Dial(ctx context.Context) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, "unix", filepath.Join(filepath.Dir(p.Program), "phone.sock"))
}

func (p *Phone) accept(listener net.Listener) {
	for {
		connection, err := listener.Accept()
		if err != nil {
			return
		}
		go func() {
			defer func() { _ = connection.Close() }()
			p.serve(connection)
		}()
	}
}

func (p *Phone) serve(connection net.Conn) {
	service, err := readRequest(connection)
	if err != nil {
		return
	}
	switch {
	case strings.HasPrefix(service, "host:connect:"):
		p.mutex.Lock()
		answer := p.connect
		p.mutex.Unlock()
		if answer == "" {
			answer = "connected to " + strings.TrimPrefix(service, "host:connect:")
		}
		_, _ = fmt.Fprintf(connection, "OKAY%04x%s", len(answer), answer)
	case strings.HasSuffix(service, ":wait-for-any-device"):
		_, _ = io.WriteString(connection, "OKAYOKAY")
	case strings.HasPrefix(service, "host:transport:"), strings.HasPrefix(service, "host:transport-id:"):
		p.mutex.Lock()
		p.asked = append(p.asked, service)
		p.mutex.Unlock()
		_, _ = io.WriteString(connection, "OKAY")
		p.serveDevice(connection)
	}
}

func (p *Phone) serveDevice(connection net.Conn) {
	service, err := readRequest(connection)
	if err != nil {
		return
	}
	if command, isCommand := strings.CutPrefix(service, "exec:"); isCommand {
		_, _ = io.WriteString(connection, "OKAY")
		p.execute(connection, command)
		return
	}
	started := p.find(strings.TrimPrefix(service, "localabstract:scrcpy_"))
	if started == nil || !started.isRunning() {
		_, _ = io.WriteString(connection, "FAIL0006closed")
		return
	}
	_, _ = io.WriteString(connection, "OKAY")
	started.join(connection)
}

func (p *Phone) find(name string) *Run {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return p.known[name]
}

func (p *Phone) execute(connection net.Conn, command string) {
	name, length := runName.FindStringSubmatch(command), jarLength.FindStringSubmatch(command)
	if name == nil || length == nil {
		return
	}
	expected, err := strconv.Atoi(length[1])
	if err != nil {
		return
	}
	p.mutex.Lock()
	started, isRefused, wakefulness := newRun(p.t, command), p.refusal, p.wakefulness
	p.known[name[1]] = started
	p.mutex.Unlock()
	if strings.Contains(command, "dumpsys power") {
		_, _ = fmt.Fprintf(connection, "mWakefulness=%s\n", wakefulness)
	} else {
		_, _ = io.WriteString(connection, "\n")
	}
	jar := make([]byte, expected)
	if _, err := io.ReadFull(connection, jar); err != nil {
		return
	}
	started.Jar = jar
	if isRefused {
		return
	}
	close(started.running)
	p.runs <- started
	last, _ := io.ReadAll(connection)
	started.last = string(bytes.TrimSpace(last))
	close(started.ended)
}

func readRequest(connection io.Reader) (string, error) {
	size := make([]byte, 4)
	if _, err := io.ReadFull(connection, size); err != nil {
		return "", err
	}
	length, err := strconv.ParseUint(string(size), 16, 16)
	if err != nil {
		return "", err
	}
	service := make([]byte, length)
	_, err = io.ReadFull(connection, service)
	return string(service), err
}
