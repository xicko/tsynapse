package install

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/executabletest"
	"github.com/xicko/tsynapse/server/internal/node/wake"
)

const (
	laptopDevice = "nLAPTOP1CNTRL"
	hubAddress   = "http://hub.example.ts.net:7420"
	hubDevice    = "nHUB1CNTRL"
)

var (
	everySystem = []string{"linux", "darwin", "windows"}
	starting    = map[string]string{"linux": "restart", "darwin": "bootstrap", "windows": "/Run"}
)

type machine struct {
	Computer
	commands  []string
	answers   map[string]func() (string, error)
	log       string
	discarded int
	ended     int
	letGo     int
	forgotten int
	inTmux    int
	tmuxFails error
	hooksFail error
}

func newMachine(t *testing.T, system string) *machine {
	t.Helper()
	home := filepath.Join(t.TempDir(), "my home")
	fake := &machine{
		answers: map[string]func() (string, error){},
		log:     `{"time":%q,"level":"INFO","msg":"linked to the hub","device":"nHUB1CNTRL"}`,
	}
	fake.Computer = Computer{
		system:     system,
		account:    account{ID: "501", Name: "me", Privileged: system == "windows"},
		home:       home,
		configs:    filepath.Join(home, "configs"),
		caches:     filepath.Join(home, "caches"),
		programs:   filepath.Join(home, "programs"),
		searchPath: "/opt/tools/bin:/usr/bin",
		executable: filepath.Join(t.TempDir(), "downloaded"),
		run:        fake.answer,
		device:     func(context.Context, string) (string, error) { return laptopDevice, nil },
		remove:     os.Remove,
		atRestart:  func(path string) error { return fmt.Errorf("%s was left for the next start", path) },
		patience:   5 * time.Second,
		pause:      5 * time.Millisecond,
		person:     func(io.Writer) (person, bool) { return nil, false },

		stopsWaking:    func(context.Context) []wake.Obstacle { return nil },
		needsSomeoneIn: func(context.Context, string) bool { return false },
	}
	fake.download(t, "the first version")
	fake.answers["launchctl print gui/501/"+launchdLabel] = notFound
	fake.answers["loginctl show-user"] = func() (string, error) { return "Linger=no", nil }
	fake.answers["systemctl is-active"] = notFound
	return fake
}

func notFound() (string, error) {
	return "", errors.New("not found")
}

func (m *machine) download(t *testing.T, content string) {
	t.Helper()
	if err := executabletest.WriteFile(m.executable, []byte(content), 0o700); err != nil {
		t.Fatal(err)
	}
}

func (m *machine) answer(_ context.Context, name string, arguments ...string) (string, error) {
	command := strings.Join(append([]string{name}, arguments...), " ")
	m.commands = append(m.commands, command)
	if slices.Contains(arguments, starting[m.system]) || slices.Contains(arguments, "kickstart") {
		entry := fmt.Sprintf(m.log, time.Now().Format(time.RFC3339Nano)) + "\n"
		values, err := config.ReadFile(m.settingsFile())
		if err != nil {
			return "", err
		}
		if err := appendTo(values[logSetting], entry); err != nil {
			return "", err
		}
	}
	for start, reply := range m.answers {
		if strings.HasPrefix(command, start) {
			return reply()
		}
	}
	return "", nil
}

func appendTo(path, entry string) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = file.WriteString(entry)
	return errors.Join(err, file.Close())
}

func (m *machine) install(t *testing.T, options Options) (string, error) {
	t.Helper()
	m.commands = nil
	var output bytes.Buffer
	err := m.Install(t.Context(), options, &output)
	return output.String(), err
}

func (m *machine) mustInstall(t *testing.T, options Options) string {
	t.Helper()
	output, err := m.install(t, options)
	if err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
	return output
}

func (m *machine) mustUninstall(t *testing.T) string {
	t.Helper()
	output, err := m.uninstall(t, "")
	if err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
	return output
}

func (m *machine) uninstall(t *testing.T, whenBusy string) (string, error) {
	t.Helper()
	m.commands = nil
	var output bytes.Buffer
	m.discarded, m.ended, m.letGo, m.forgotten = 0, 0, 0, 0
	remains := Remains{
		KeptTerminals: func() (int, error) { return m.inTmux, m.tmuxFails },
		EndTerminals: func() {
			sockets, err := filepath.Glob(filepath.Join(m.folder(), terminalsName, "*"))
			if err != nil {
				t.Error(err)
			}
			m.ended += len(sockets)
		},
		EndFolders: func() {
			states, err := filepath.Glob(filepath.Join(m.folder(), foldersName, "*"))
			if err != nil {
				t.Error(err)
			}
			m.letGo += len(states)
		},
		ForgetAgents: func() error {
			m.forgotten++
			return m.hooksFail
		},
		DiscardUnfinished: func() error {
			states, err := filepath.Glob(filepath.Join(m.folder(), filesName, "*"))
			m.discarded += len(states)
			return err
		},
	}
	err := m.Uninstall(t.Context(), whenBusy, &output, remains)
	return output.String(), err
}

func (m *machine) values(t *testing.T) map[string]string {
	t.Helper()
	values, err := config.ReadFile(m.settingsFile())
	if err != nil {
		t.Fatal(err)
	}
	return values
}

func (m *machine) files(t *testing.T) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(m.home, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			files = append(files, strings.TrimPrefix(path, m.home+string(filepath.Separator)))
		}
		return err
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	return files
}

func (m *machine) ran(part string) bool {
	return slices.ContainsFunc(m.commands, func(command string) bool { return strings.Contains(command, part) })
}

func read(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func wantMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	information, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && information.Mode().Perm() != want {
		t.Errorf("%s has mode %v, want %v", path, information.Mode().Perm(), want)
	}
}

func wantText(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(text, part) {
			t.Errorf("%q is missing in:\n%s", part, text)
		}
	}
}
