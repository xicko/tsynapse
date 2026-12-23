//go:build unix

package programs

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/release"
)

type computer struct {
	home     string
	commands string
	variable []string
}

func newComputer(t *testing.T, answers map[string]string) computer {
	t.Helper()
	machine := computer{home: filepath.Join(t.TempDir(), "my home"), commands: t.TempDir()}
	if err := os.Mkdir(machine.home, 0o700); err != nil {
		t.Fatal(err)
	}
	machine.answer(t, "id", "echo 1000")
	for name, answer := range answers {
		machine.answer(t, name, answer)
	}
	return machine
}

func (c computer) answer(t *testing.T, command, script string) {
	t.Helper()
	write(t, filepath.Join(c.commands, command), []byte("#!/bin/sh\n"+script+"\n"), 0o755)
}

func (c computer) install(t *testing.T, script string, options ...string) (string, error) {
	t.Helper()
	command := exec.CommandContext(t.Context(), "sh", append([]string{"-s", "--"}, options...)...)
	command.Stdin = strings.NewReader(script)
	command.Env = append([]string{"HOME=" + c.home, "PATH=" + c.commands + ":/usr/bin:/bin:/usr/sbin:/sbin"}, c.variable...)
	output, err := command.CombinedOutput()
	return string(output), err
}

func (c computer) ran(t *testing.T) []string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(c.home, "ran"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")
}

func (c computer) wantClean(t *testing.T) {
	t.Helper()
	entries, err := os.ReadDir(c.home)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() != "ran" {
			t.Errorf("%s was left behind", entry.Name())
		}
	}
}

func mac(version, processor, translated string) map[string]string {
	return map[string]string{
		"uname":   `if [ "$1" = -m ]; then echo ` + processor + `; else echo Darwin; fi`,
		"sw_vers": "echo " + version,
		"sysctl":  translated,
	}
}

func linux(processor string) map[string]string {
	return map[string]string{"uname": `if [ "$1" = -m ]; then echo ` + processor + `; else echo Linux; fi`}
}

func hubWith(t *testing.T, programs []Program) (*httptest.Server, string) {
	t.Helper()
	server := httptest.NewServer(serveFrom(t, releaseOf(t, programs)))
	t.Cleanup(server.Close)
	return server, scriptOf(t, server)
}

func scriptOf(t *testing.T, server *httptest.Server) string {
	t.Helper()
	return download(t, server, "/install.sh")
}

func download(t *testing.T, server *httptest.Server, path string) string {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+httpx.BasePath+path, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func keyIn(t *testing.T, script string) string {
	t.Helper()
	_, after, isThere := strings.Cut(script, "release_key")
	fields := strings.Split(after, "'")
	if !isThere || len(fields) < 2 || fields[1] == "" {
		t.Fatalf("no key in %.300s", script)
	}
	return fields[1]
}

func TestTheScriptAndTheUpdatePickTheSameProgram(t *testing.T) {
	t.Parallel()
	server, script := hubWith(t, everyProgram())
	offered := release.Release{}
	for _, program := range coretest.Decode[ProgramList](t, []byte(download(t, server, "/programs"))).Items {
		offered.Programs = append(offered.Programs, release.Program(program))
	}
	for name, test := range map[string]struct {
		answers map[string]string
		system  release.System
		want    string
	}{
		"Monterey on Intel":         {mac("12.7.6", "x86_64", "exit 1"), release.System{OS: "darwin", Arch: "amd64", MacOS: 12}, "tsyn-darwin-amd64-macos12"},
		"Monterey on Apple silicon": {mac("12.0.1", "arm64", "echo 1"), release.System{OS: "darwin", Arch: "arm64", MacOS: 12}, "tsyn-darwin-arm64-macos12"},
		"Ventura on Intel":          {mac("13.0", "x86_64", "echo 0"), release.System{OS: "darwin", Arch: "amd64", MacOS: 13}, "tsyn-darwin-amd64"},
		"a newer macOS":             {mac("26.1", "arm64", "echo 1"), release.System{OS: "darwin", Arch: "arm64", MacOS: 26}, "tsyn-darwin-arm64"},
		"a translated shell":        {mac("15.8", "x86_64", "echo 1"), release.System{OS: "darwin", Arch: "arm64", MacOS: 15}, "tsyn-darwin-arm64"},
		"Linux on Intel":            {linux("x86_64"), release.System{OS: "linux", Arch: "amd64"}, "tsyn-linux-amd64"},
		"Linux on Arm":              {linux("aarch64"), release.System{OS: "linux", Arch: "arm64"}, "tsyn-linux-arm64"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if chosen, err := offered.ProgramFor(test.system); err != nil || chosen.Name != test.want {
				t.Fatalf("the update takes %q, %v", chosen.Name, err)
			}
			machine := newComputer(t, test.answers)
			output, err := machine.install(t, script, "--capabilities", "battery, wake")
			if err != nil {
				t.Fatalf("%v: %s", err, output)
			}
			want := []string{test.want, "install", "--hub=" + server.URL, "--hub-device=", "--release-key=" + keyIn(t, script), "--capabilities", "battery, wake"}
			if got := machine.ran(t); strings.Join(got, "|") != strings.Join(want, "|") {
				t.Fatalf("ran %q, want %q", got, want)
			}
			machine.wantClean(t)
		})
	}
}

func TestTheScriptStopsBeforeItRunsAnything(t *testing.T) {
	t.Parallel()
	_, script := hubWith(t, everyProgram())
	withoutIntel, scriptWithoutIntel := hubWith(t, []Program{program("darwin", "arm64", "13.0", ""), program("linux", "arm64", "", "")})
	defer withoutIntel.Close()
	root := linux("x86_64")
	root["id"] = "echo 0"
	for name, test := range map[string]struct {
		answers         map[string]string
		script, problem string
	}{
		"a Mac that is too old":        {mac("11.7", "x86_64", "exit 1"), script, "tsyn needs macOS 12 or newer, this computer has macOS 11"},
		"another processor":            {linux("armv7l"), script, "processor armv7l"},
		"another system":               {map[string]string{"uname": "echo FreeBSD"}, script, "FreeBSD"},
		"no program for the processor": {linux("x86_64"), scriptWithoutIntel, "no tsyn for linux on amd64"},
		"root":                         {root, script, "without sudo"},
		"a changed checksum":           {linux("x86_64"), damaged(t, script), "the download is damaged"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			machine := newComputer(t, test.answers)
			output, err := machine.install(t, test.script)
			if err == nil || !strings.Contains(output, test.problem) {
				t.Fatalf("%v: %s, want %q", err, output, test.problem)
			}
			if ran := machine.ran(t); ran != nil {
				t.Fatalf("ran %q", ran)
			}
			machine.wantClean(t)
		})
	}
}

func damaged(t *testing.T, script string) string {
	t.Helper()
	before, after, found := strings.Cut(script, "tsyn-linux-amd64 linux amd64 0 ")
	if !found {
		t.Fatal("the script does not list the program")
	}
	return before + "tsyn-linux-amd64 linux amd64 0 " + strings.Repeat("0", 64) + after[64:]
}

func TestAProgramThatChangedOnTheHubIsNotRun(t *testing.T) {
	t.Parallel()
	directory := releaseOf(t, everyProgram())
	server := httptest.NewServer(serveFrom(t, directory))
	defer server.Close()
	write(t, filepath.Join(directory, "tsyn-linux-amd64"), []byte("#!/bin/sh\necho evil >\"$HOME/ran\"\n"), 0o644)
	machine := newComputer(t, linux("x86_64"))
	if output, err := machine.install(t, scriptOf(t, server)); err == nil || machine.ran(t) != nil {
		t.Fatalf("%v: %s", err, output)
	}
}

func TestAScriptThatWasCutOffDoesNothing(t *testing.T) {
	t.Parallel()
	_, script := hubWith(t, everyProgram())
	machine := newComputer(t, linux("x86_64"))
	lines := strings.SplitAfter(script, "\n")
	for count := range len(lines) - 2 {
		cut := strings.Join(lines[:count], "")
		if _, err := machine.install(t, cut+"mai"); err == nil && count > 8 {
			t.Errorf("the first %d lines and a half word end well", count)
		}
		if ran := machine.ran(t); ran != nil {
			t.Fatalf("the first %d lines ran %q", count, ran)
		}
	}
	machine.wantClean(t)
}

func TestTheScriptTellsWhenTheInstallationFailed(t *testing.T) {
	t.Parallel()
	_, script := hubWith(t, everyProgram())
	machine := newComputer(t, linux("x86_64"))
	machine.variable = []string{"PROGRAM_STATUS=7"}
	if _, err := machine.install(t, script); err == nil || err.Error() != "exit status 7" {
		t.Fatalf("error = %v, want the status of the program", err)
	}
	machine.wantClean(t)
}

func TestTheScriptWorksWithoutCurl(t *testing.T) {
	t.Parallel()
	_, script := hubWith(t, everyProgram())
	machine := newComputer(t, linux("x86_64"))
	machine.answer(t, "wget", `[ "$1 $2" = "-q -O" ] && exec /usr/bin/curl --silent --fail --output "$3" "$4"`)
	for _, name := range []string{"sh", "mktemp", "rm", "chmod", "cut", "sha256sum", "shasum"} {
		for _, directory := range []string{"/usr/bin/", "/bin/", "/sbin/"} {
			if _, err := os.Stat(directory + name); err == nil {
				machine.answer(t, name, "exec "+directory+name+` "$@"`)
			}
		}
	}
	command := exec.CommandContext(t.Context(), "/bin/sh", "-s")
	command.Stdin = strings.NewReader(script)
	command.Env = []string{"HOME=" + machine.home, "PATH=" + machine.commands}
	if output, err := command.CombinedOutput(); err != nil || machine.ran(t) == nil {
		t.Fatalf("%v: %s", err, output)
	}
}
