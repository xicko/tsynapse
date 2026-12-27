//go:build unix

package programs

import (
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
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
		"CFFIXED_USER_HOME=" + c.home,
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

func (c windowsComputer) desktopIcon() string {
	return filepath.Join(c.home, "Desktop", "tsynapse.lnk")
}

func (c windowsComputer) wantClean(t *testing.T) {
	t.Helper()
	if err := os.Remove(filepath.Dir(c.desktopIcon())); err != nil && !os.IsNotExist(err) {
		t.Errorf("the desktop is not empty: %v", err)
	}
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

const shortcutsWorkHere = `
function New-Object {
  param([Parameter(Position = 0)] [string] $TypeName, [string] $ComObject)
  if (-not $ComObject) { return Microsoft.PowerShell.Utility\New-Object $TypeName }
  $made = [pscustomobject]@{ Path = ''; TargetPath = ''; Arguments = ''; IconLocation = ''; Description = '' }
  $made | Add-Member -MemberType ScriptMethod -Name CreateShortcut -Value {
    param($path)
    $this.Path = $path
    if (Test-Path $path) { $this.TargetPath = (Get-Content -Raw $path).Split(' ')[0] }
    $this
  }
  $made | Add-Member -MemberType ScriptMethod -Name Save -Value {
    Set-Content -Path $this.Path -Value "$($this.TargetPath) $($this.Arguments) $($this.IconLocation)"
  }
  $made
}
`

func TestTheWindowsScriptPutsTheHubIntoTheStartMenu(t *testing.T) {
	t.Parallel()
	hub, _ := hubWith(t, everyProgram())
	address, err := url.Parse(hub.URL)
	if err != nil {
		t.Fatal(err)
	}
	withPicture := http.NewServeMux()
	withPicture.Handle("/", httputil.NewSingleHostReverseProxy(address))
	withPicture.HandleFunc("GET /favicon.ico", func(response http.ResponseWriter, _ *http.Request) {
		_, _ = response.Write([]byte("a picture"))
	})
	server := httptest.NewServer(withPicture)
	t.Cleanup(server.Close)
	script := strings.ReplaceAll(download(t, hub, "/install.ps1"), hub.URL, server.URL)
	for name, hasEdge := range map[string]bool{"with Edge": true, "without Edge": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			machine := newWindowsComputer(t)
			folder := t.TempDir()
			edge := filepath.Join(folder, "Microsoft", "Edge", "Application", "msedge.exe")
			menu := filepath.Join(folder, "Microsoft", "Windows", "Start Menu", "Programs")
			programs := filepath.Join(folder, "Programs", "tsynapse")
			sendTo := filepath.Join(folder, "Microsoft", "Windows", "SendTo")
			for _, needed := range []string{filepath.Dir(edge), menu, programs, sendTo} {
				if err := os.MkdirAll(needed, 0o700); err != nil {
					t.Fatal(err)
				}
			}
			sender := filepath.Join(programs, "tsyn.exe")
			write(t, sender, nil, 0o700)
			if hasEdge {
				write(t, edge, nil, 0o700)
			}
			output, err := machine.install(t, shortcutsWorkHere+script, "", "ProgramFiles="+folder, "LOCALAPPDATA="+folder, "APPDATA="+folder)
			if err != nil {
				t.Fatalf("%v: %s", err, output)
			}
			picture := filepath.Join(programs, "tsynapse.ico")
			shortcut, err := os.ReadFile(filepath.Join(sendTo, "tsynapse.lnk"))
			if want := sender + " send --ask " + picture; err != nil || strings.TrimSpace(string(shortcut)) != want || !strings.Contains(output, `"tsynapse" under "Send to"`) {
				t.Fatalf("the Explorer sends with %q, %v, want %q: %s", shortcut, err, want, output)
			}
			entry, missing := os.ReadFile(filepath.Join(menu, "tsynapse in Edge.lnk"))
			if !hasEdge {
				if missing == nil || !strings.Contains(output, "Open "+server.URL+" in a browser") {
					t.Fatalf("made %q and said %s", entry, output)
				}
				return
			}
			want := edge + " --app=" + server.URL + " " + picture
			if missing != nil || strings.TrimSpace(string(entry)) != want || !strings.Contains(output, `"tsynapse in Edge" in the Start menu`) {
				t.Fatalf("the entry is %q, %v, want %q: %s", entry, missing, want, output)
			}
			if content, err := os.ReadFile(picture); err != nil || string(content) != "a picture" {
				t.Fatalf("the picture is %q, %v", content, err)
			}
		})
	}
}

func TestTheWindowsScriptLeavesTheEntryOfTheApp(t *testing.T) {
	t.Parallel()
	server, _ := hubWith(t, everyProgram())
	script := strings.ReplaceAll(download(t, server, "/install.ps1"), "Save-File -Address 'favicon.ico'", "New-Item")
	for name, isThere := range map[string]bool{"while the app is there": true, "after the app is gone": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			machine := newWindowsComputer(t)
			folder := t.TempDir()
			app := filepath.Join(folder, "elsewhere", "tsynapse.exe")
			entry := filepath.Join(folder, "Microsoft", "Windows", "SendTo", "tsynapse.lnk")
			for _, needed := range []string{filepath.Dir(app), filepath.Dir(entry), filepath.Join(folder, "Programs", "tsynapse")} {
				if err := os.MkdirAll(needed, 0o700); err != nil {
					t.Fatal(err)
				}
			}
			if isThere {
				write(t, app, nil, 0o700)
			}
			write(t, entry, []byte(app+" --send"), 0o600)
			output, err := machine.install(t, shortcutsWorkHere+script, "", "LOCALAPPDATA="+folder, "APPDATA="+folder)
			if err != nil {
				t.Fatalf("%v: %s", err, output)
			}
			made, err := os.ReadFile(entry)
			if stays := strings.HasSuffix(string(made), " --send"); err != nil || stays != isThere {
				t.Fatalf("the entry is %q, %v, and the app is there: %v: %s", made, err, isThere, output)
			}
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
