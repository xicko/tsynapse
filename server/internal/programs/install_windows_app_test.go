//go:build unix

package programs

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func windowsApp(arch string) ReleasedApp {
	return ReleasedApp{
		Name: "tsynapse-windows-" + arch + "-setup.exe", OS: "windows", Arch: arch, Bundle: "nsis",
		Version: "1.357.960", Signature: "c2lnbmVk",
	}
}

type windowsFolders struct {
	settings string
	app      string
	edge     string
}

func newWindowsFolders(t *testing.T) windowsFolders {
	t.Helper()
	folder := t.TempDir()
	menu := filepath.Join(folder, "Microsoft", "Windows", "Start Menu", "Programs")
	if err := os.MkdirAll(menu, 0o700); err != nil {
		t.Fatal(err)
	}
	return windowsFolders{
		settings: folder,
		app:      filepath.Join(folder, "tsynapse", "tsynapse.exe"),
		edge:     filepath.Join(menu, "tsynapse in Edge.lnk"),
	}
}

func (f windowsFolders) install(t *testing.T, directory, options string) (output string, machine windowsComputer) {
	t.Helper()
	machine = newWindowsComputer(t)
	output = f.installOn(t, machine, directory, options)
	machine.wantClean(t)
	return output, machine
}

func (f windowsFolders) installOn(t *testing.T, machine windowsComputer, directory, options string) string {
	t.Helper()
	server := httptest.NewServer(serveFrom(t, directory))
	defer server.Close()
	output, err := machine.install(t, download(t, server, "/install.ps1"), options, "LOCALAPPDATA="+f.settings, "APPDATA="+f.settings)
	if err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	return output
}

func (f windowsFolders) installed(t *testing.T) string {
	t.Helper()
	content, err := os.ReadFile(f.app)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(content))
}

func TestAWindowsComputerGetsTheAppWithTheSameCommand(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		apps    []ReleasedApp
		options string
		want    string
	}{
		"the app":               {[]ReleasedApp{macApp("amd64", "12.0"), windowsApp("arm64"), windowsApp("amd64")}, "", "/S"},
		"without the app":       {[]ReleasedApp{windowsApp("amd64")}, "--without-app", ""},
		"another processor":     {[]ReleasedApp{windowsApp("arm64")}, "", ""},
		"no app in the release": {nil, "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			folders := newWindowsFolders(t)
			write(t, folders.edge, nil, 0o600)
			directory, _ := releaseWithApps(t, append([]ReleasedApp{}, test.apps...))
			output, machine := folders.install(t, directory, test.options+" --capabilities battery")
			if got := folders.installed(t); got != test.want {
				t.Fatalf("installed with %q, want %q: %s", got, test.want, output)
			}
			if _, err := os.Stat(folders.edge); os.IsNotExist(err) != (test.want != "") {
				t.Fatalf("the entry for Edge: %v", err)
			}
			if ran := strings.Join(machine.ran(t), "|"); !strings.HasSuffix(ran, "|--capabilities|battery") || strings.Contains(ran, "without-app") {
				t.Fatalf("ran %q", ran)
			}
		})
	}
}

func TestAnIconThatWasOnTheDesktopStays(t *testing.T) {
	t.Parallel()
	folders, machine := newWindowsFolders(t), newWindowsComputer(t)
	if err := os.Mkdir(filepath.Dir(machine.desktopIcon()), 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, machine.desktopIcon(), []byte("mine"), 0o600)
	directory, _ := releaseWithApps(t, []ReleasedApp{windowsApp("amd64")})
	output := folders.installOn(t, machine, directory, "")
	if _, err := os.Stat(machine.desktopIcon()); err != nil || folders.installed(t) != "/S" {
		t.Fatalf("%v: %s", err, output)
	}
}

func TestAnAppThatIsOnWindowsAlreadyStaysAsItIs(t *testing.T) {
	t.Parallel()
	folders := newWindowsFolders(t)
	if err := os.Mkdir(filepath.Dir(folders.app), 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, folders.app, []byte("mine"), 0o600)
	directory, _ := releaseWithApps(t, []ReleasedApp{windowsApp("amd64")})
	if output, _ := folders.install(t, directory, ""); folders.installed(t) != "mine" || !strings.Contains(output, "already on this computer") {
		t.Fatal(output)
	}
}

func TestADamagedAppForWindowsIsLeftOutAndTheComputerWorks(t *testing.T) {
	t.Parallel()
	folders := newWindowsFolders(t)
	directory, _ := releaseWithApps(t, []ReleasedApp{windowsApp("amd64")})
	write(t, filepath.Join(directory, "tsynapse-windows-amd64-setup.exe"), []byte("#!/bin/sh\nmkdir \"$LOCALAPPDATA/evil\"\n"), 0o644)
	output, _ := folders.install(t, directory, "")
	if _, err := os.Stat(filepath.Join(folders.settings, "evil")); err == nil || folders.installed(t) != "" {
		t.Fatal("a damaged app was started")
	}
	if !strings.Contains(output, "could not be installed") || !strings.Contains(output, "in a browser") {
		t.Fatal(output)
	}
}
