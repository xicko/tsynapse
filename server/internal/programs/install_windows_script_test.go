//go:build unix

package programs

import (
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const programsCanRunHere = `
function Get-FileHash {
  param([string] $Algorithm, [string] $Path)
  chmod 700 $Path
  Microsoft.PowerShell.Utility\Get-FileHash -Algorithm $Algorithm -Path $Path
}
`

type windowsComputer struct {
	computer
	shell     string
	temporary string
}

func newWindowsComputer(t *testing.T) windowsComputer {
	t.Helper()
	shell, err := exec.LookPath("pwsh")
	if err != nil {
		t.Skip("PowerShell is not on this computer")
	}
	return windowsComputer{computer: newComputer(t, nil), shell: shell, temporary: t.TempDir()}
}

func (c windowsComputer) install(t *testing.T, script, options string, variables ...string) (string, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "install.ps1")
	write(t, path, []byte(script), 0o600)
	line := programsCanRunHere + "& ([scriptblock]::Create((Get-Content -Raw '" + path + "'))) " + options
	command := exec.CommandContext(t.Context(), c.shell, "-NoProfile", "-NonInteractive", "-Command", line)
	command.Env = append([]string{
		"HOME=" + c.home,
		"TMPDIR=" + c.temporary,
		"XDG_CACHE_HOME=" + t.TempDir(),
		"XDG_DATA_HOME=" + t.TempDir(),
		"XDG_CONFIG_HOME=" + t.TempDir(),
		"PATH=/usr/bin:/bin",
		"PROCESSOR_ARCHITECTURE=AMD64",
		"POWERSHELL_TELEMETRY_OPTOUT=1",
	}, variables...)
	output, err := command.CombinedOutput()
	return string(output), err
}

func (c windowsComputer) wantClean(t *testing.T) {
	t.Helper()
	c.computer.wantClean(t)
	if left, err := filepath.Glob(filepath.Join(c.temporary, "tsynapse-*")); err != nil || len(left) > 0 {
		t.Errorf("left behind: %q, %v", left, err)
	}
}

func TestTheWindowsScriptPassesTheOptionsOn(t *testing.T) {
	t.Parallel()
	server, _ := hubWith(t, everyProgram())
	script := download(t, server, "/install.ps1")
	for options, want := range map[string][]string{
		"":                                     nil,
		`--capabilities battery,wake,terminal`: {"--capabilities", "battery,wake,terminal"},
		`--capabilities "battery,wake"`:        {"--capabilities", "battery,wake"},
		`--capabilities=agent,wake --agent-roots C:\code,D:\work`: {"--capabilities=agent,wake", "--agent-roots", `C:\code,D:\work`},
		`--receive-dir 'C:\my files'`:                             {"--receive-dir", `C:\my files`},
	} {
		t.Run(options, func(t *testing.T) {
			t.Parallel()
			machine := newWindowsComputer(t)
			output, err := machine.install(t, script, options)
			if err != nil {
				t.Fatalf("%v: %s", err, output)
			}
			all := append([]string{"tsyn-windows-amd64.exe", "install", "--hub=" + server.URL, "--hub-device=", "--release-key=" + keyIn(t, script)}, want...)
			if got := machine.ran(t); !slices.Equal(got, all) {
				t.Fatalf("ran %q, want %q", got, all)
			}
			machine.wantClean(t)
		})
	}
}

func TestTheWindowsScriptAsksNoProxy(t *testing.T) {
	t.Parallel()
	server, _ := hubWith(t, everyProgram())
	proxy := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) {
		t.Errorf("a proxy was asked for %s", request.URL)
	}))
	defer proxy.Close()
	machine := newWindowsComputer(t)
	if output, err := machine.install(t, download(t, server, "/install.ps1"), "", "http_proxy="+proxy.URL, "all_proxy="+proxy.URL); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
}

func TestTheWindowsScriptTellsWhatWentWrong(t *testing.T) {
	t.Parallel()
	directory := releaseOf(t, everyProgram())
	server := httptest.NewServer(serveFrom(t, directory))
	defer server.Close()
	script := download(t, server, "/install.ps1")
	for name, test := range map[string]struct {
		variable, problem string
		runs              bool
	}{
		"another processor":   {"PROCESSOR_ARCHITECTURE=x86", "no tsyn for the processor x86", false},
		"a missing program":   {"PROCESSOR_ARCHITECTURE=ARM64", "no tsyn for Windows on arm64", false},
		"a program that ends": {"PROGRAM_STATUS=7", "the installation did not finish", true},
	} {
		t.Run(name, func(t *testing.T) {
			machine := newWindowsComputer(t)
			output, err := machine.install(t, script, "", test.variable)
			if err == nil || !strings.Contains(output, test.problem) || (machine.ran(t) != nil) != test.runs {
				t.Fatalf("%v: %s, want %q", err, output, test.problem)
			}
			machine.wantClean(t)
		})
	}

	write(t, filepath.Join(directory, "tsyn-windows-amd64.exe"), []byte("#!/bin/sh\necho evil >\"$HOME/ran\"\n"), 0o644)
	machine := newWindowsComputer(t)
	if output, err := machine.install(t, script, ""); err == nil || machine.ran(t) != nil {
		t.Fatalf("a program that changed on the hub was started: %v: %s", err, output)
	}
	machine.wantClean(t)
}
