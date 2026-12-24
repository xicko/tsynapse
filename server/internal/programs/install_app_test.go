//go:build unix

package programs

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func macApp(arch, minimum string) ReleasedApp {
	return ReleasedApp{
		Name: "tsynapse-darwin-" + arch + ".app.tar.gz", OS: "darwin", Arch: arch, Bundle: "app",
		Version: "1.357.960", MinimumSystem: minimum, Signature: "c2lnbmVk",
	}
}

func scriptWithApps(t *testing.T, applications string, apps ...ReleasedApp) (script, directory string) {
	t.Helper()
	directory, _ = releaseWithApps(t, apps)
	server := httptest.NewServer(serveFrom(t, directory))
	t.Cleanup(server.Close)
	before, after, isThere := strings.Cut(scriptOf(t, server), "\napplications=/Applications\n")
	if !isThere || strings.Contains(after, "=/Applications") {
		t.Fatal("the script would write to the real folder")
	}
	return before + "\napplications='" + applications + "'\n" + after, directory
}

func appIn(t *testing.T, folder string) string {
	t.Helper()
	name, err := os.ReadFile(filepath.Join(folder, "tsynapse.app", "name"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(name)
}

func TestAMacGetsTheAppWithTheSameCommand(t *testing.T) {
	t.Parallel()
	monterey := mac("12.7.6", "x86_64", "exit 1")
	both := []ReleasedApp{macApp("amd64", "12.0"), macApp("arm64", "12.0")}
	for name, test := range map[string]struct {
		answers map[string]string
		apps    []ReleasedApp
		options []string
		want    string
	}{
		"Monterey on Intel":        {monterey, both, nil, "tsynapse-darwin-amd64.app.tar.gz"},
		"a newer Apple silicon":    {mac("15.8", "arm64", "echo 1"), both, nil, "tsynapse-darwin-arm64.app.tar.gz"},
		"without the app":          {monterey, both, []string{"--without-app"}, ""},
		"an app for newer systems": {monterey, []ReleasedApp{macApp("amd64", "13.0")}, nil, ""},
		"no app in the release":    {monterey, nil, nil, ""},
		"Linux":                    {linux("x86_64"), both, nil, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			applications := t.TempDir()
			script, _ := scriptWithApps(t, applications, append([]ReleasedApp{}, test.apps...)...)
			machine := newComputer(t, test.answers)
			output, err := machine.install(t, script, append(test.options, "--capabilities", "battery, wake")...)
			if err != nil {
				t.Fatalf("%v: %s", err, output)
			}
			if got := appIn(t, applications); got != test.want {
				t.Fatalf("installed %q, want %q: %s", got, test.want, output)
			}
			ran := strings.Join(machine.ran(t), "|")
			if !strings.HasSuffix(ran, "|--capabilities|battery, wake") || strings.Contains(ran, "without-app") {
				t.Fatalf("ran %q", ran)
			}
			machine.wantClean(t)
		})
	}
}

func TestAnAppThatIsThereStaysAsItIs(t *testing.T) {
	t.Parallel()
	applications := t.TempDir()
	present := filepath.Join(applications, "tsynapse.app")
	if err := os.Mkdir(present, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(present, "name"), []byte("mine"), 0o644)
	script, _ := scriptWithApps(t, applications, macApp("amd64", "12.0"))
	machine := newComputer(t, mac("12.7.6", "x86_64", "exit 1"))
	output, err := machine.install(t, script)
	if err != nil || appIn(t, applications) != "mine" || !strings.Contains(output, "already in") {
		t.Fatalf("%v: %s", err, output)
	}
}

func TestSomebodyWhoMayNotWriteThereGetsTheAppInTheirOwnFolder(t *testing.T) {
	t.Parallel()
	script, _ := scriptWithApps(t, filepath.Join(t.TempDir(), "locked"), macApp("amd64", "12.0"))
	machine := newComputer(t, mac("12.7.6", "x86_64", "exit 1"))
	output, err := machine.install(t, script)
	if err != nil || appIn(t, filepath.Join(machine.home, "Applications")) == "" {
		t.Fatalf("%v: %s", err, output)
	}
}

func TestADamagedAppIsLeftOutAndTheComputerWorks(t *testing.T) {
	t.Parallel()
	applications := t.TempDir()
	script, directory := scriptWithApps(t, applications, macApp("amd64", "12.0"))
	write(t, filepath.Join(directory, "tsynapse-darwin-amd64.app.tar.gz"), packedApp("evil"), 0o644)
	machine := newComputer(t, mac("12.7.6", "x86_64", "exit 1"))
	output, err := machine.install(t, script)
	if err != nil || appIn(t, applications) != "" || machine.ran(t) == nil || !strings.Contains(output, "could not be installed") {
		t.Fatalf("%v: %s", err, output)
	}
	machine.wantClean(t)
}
