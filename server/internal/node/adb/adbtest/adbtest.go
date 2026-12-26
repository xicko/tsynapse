package adbtest

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const header = "List of devices attached\n"

type Phone struct {
	Path  string
	state *os.Root
	t     *testing.T
}

func New(t *testing.T) *Phone {
	t.Helper()
	_, source, _, found := runtime.Caller(0)
	if !found {
		t.Fatal("find the fake adb")
	}
	directory := t.TempDir()
	path := filepath.Join(directory, "adb")
	if err := os.Symlink(filepath.Join(filepath.Dir(source), "fake", "adb.sh"), path); err != nil {
		t.Fatal(err)
	}
	state, err := os.OpenRoot(directory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = state.Close() })
	phone := &Phone{Path: path, state: state, t: t}
	phone.Version("34.0.4-debian")
	phone.serve(directory)
	return phone
}

func (p *Phone) serve(directory string) {
	p.t.Helper()
	folder, err := os.MkdirTemp("", "adb-")
	if err != nil {
		p.t.Fatal(err)
	}
	socket := filepath.Join(folder, "server.sock")
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", socket)
	if err != nil {
		p.t.Fatal(err)
	}
	p.t.Cleanup(func() {
		_ = listener.Close()
		_ = os.RemoveAll(folder)
	})
	go func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			_ = connection.Close()
		}
	}()
	if err := os.Symlink(socket, filepath.Join(directory, "server.sock")); err != nil {
		p.t.Fatal(err)
	}
}

func (p *Phone) Version(version string) {
	p.t.Helper()
	p.write("version", "Android Debug Bridge version 1.0.41\nVersion "+version+"\n")
}

func (p *Phone) ListCables(lines ...string) {
	p.t.Helper()
	p.write("cables", header+strings.Join(lines, "\n")+"\n\n")
}

func (p *Phone) CallsThatSeeCables() []string {
	p.t.Helper()
	var calls []string
	for _, call := range p.lines("sees-usb") {
		if arguments, sees := strings.CutPrefix(call, "1 "); sees {
			calls = append(calls, arguments)
		}
	}
	return calls
}

func (p *Phone) List(lines ...string) {
	p.t.Helper()
	p.write("devices", header+strings.Join(lines, "\n")+"\n\n")
}

func (p *Phone) ListAfterConnect(lines ...string) {
	p.t.Helper()
	p.write("devices-after-connect", header+strings.Join(lines, "\n")+"\n\n")
}

func (p *Phone) AnswerConnect(output string) {
	p.t.Helper()
	p.write("connect", output+"\n")
}

func (p *Phone) AnswerPair(output string) {
	p.t.Helper()
	p.write("pair", output+"\n")
}

func (p *Phone) Codes() []string {
	p.t.Helper()
	return p.lines("codes")
}

func (p *Phone) Keyguard(dump string) {
	p.t.Helper()
	p.write("keyguard", dump+"\n")
}

func (p *Phone) KeyguardAfter(command, dump string) {
	p.t.Helper()
	p.write("keyguard-after-"+command, dump+"\n")
}

func (p *Phone) KeyguardAfterPIN(second int, dump string) {
	p.t.Helper()
	p.write(fmt.Sprintf("keyguard-after-pin-%d", second), dump+"\n")
}

func (p *Phone) FailKeyguard() {
	p.t.Helper()
	p.write("keyguard-failure", "")
}

func (p *Phone) Install(launcher, installed, usage []string) {
	p.t.Helper()
	p.write("launcher", strings.Join(launcher, "\n")+"\n")
	p.write("installed", strings.Join(installed, "\n")+"\n")
	p.write("usage", strings.Join(usage, "\n")+"\n")
}

func (p *Phone) AnswerUninstall(output string) {
	p.t.Helper()
	p.write("uninstall", output+"\n")
}

func (p *Phone) FailStart() {
	p.t.Helper()
	p.write("start-failure", "")
}

func (p *Phone) Started() []string {
	p.t.Helper()
	return p.lines("started")
}

func (p *Phone) HoldLists() {
	p.t.Helper()
	p.write("held-lists", "")
}

func (p *Phone) ReleaseLists() {
	p.t.Helper()
	if err := p.state.Remove("held-lists"); err != nil {
		p.t.Fatal(err)
	}
}

func (p *Phone) FailInput(output string) {
	p.t.Helper()
	p.write("input-failure", output+"\n")
}

func (p *Phone) Calls() []string {
	p.t.Helper()
	return p.lines("calls")
}

func (p *Phone) Inputs() []string {
	p.t.Helper()
	return p.lines("inputs")
}

func (p *Phone) Read(name string) string {
	p.t.Helper()
	content, err := p.state.ReadFile(name)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		p.t.Fatal(err)
	}
	return string(content)
}

func (p *Phone) lines(name string) []string {
	p.t.Helper()
	return strings.FieldsFunc(p.Read(name), func(character rune) bool { return character == '\n' })
}

func (p *Phone) write(name, content string) {
	p.t.Helper()
	if err := p.state.WriteFile(name, []byte(content), 0o600); err != nil {
		p.t.Fatal(err)
	}
}
