package programs

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/release/releasetest"
)

const hubHost = "hub.example.ts.net:7420"

func TestTheHubListsAndGivesOutItsPrograms(t *testing.T) {
	t.Parallel()
	handler := serveFrom(t, releaseOf(t, everyProgram()))
	response := get(t, handler, hubHost, "/programs")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	listed := coretest.Decode[ProgramList](t, response.Body.Bytes())
	if listed.Version != "1.2.3" || len(listed.Items) != len(everyProgram()) {
		t.Fatalf("listed %+v", listed)
	}
	for _, program := range listed.Items {
		response := get(t, handler, hubHost, "/programs/"+program.Name)
		coretest.WantStatus(t, response.Code, http.StatusOK)
		if response.Body.String() != string(contentOf(program.Name)) {
			t.Errorf("%s has another content", program.Name)
		}
		if response.Header().Get("ETag") != `"`+program.SHA256+`"` || response.Header().Get("Content-Type") != "application/octet-stream" {
			t.Errorf("%s has the headers %v", program.Name, response.Header())
		}
	}
}

func TestOnlyListedProgramsAreGivenOut(t *testing.T) {
	t.Parallel()
	directory := releaseOf(t, everyProgram())
	write(t, filepath.Join(directory, "tsyn-secret"), []byte("not listed"), 0o600)
	handler := serveFrom(t, directory)
	for _, name := range []string{"tsyn-secret", "programs.json", "..%2fprograms.json", "tsyn-linux-arm64%00", "tsyn-plan9-amd64"} {
		coretest.WantStatus(t, get(t, handler, hubHost, "/programs/"+name).Code, http.StatusNotFound)
	}
}

func TestAProgramIsNotReadOutsideItsFolder(t *testing.T) {
	t.Parallel()
	programs := everyProgram()
	directory := releaseOf(t, programs)
	outside := filepath.Join(t.TempDir(), "secret")
	write(t, outside, []byte("secret"), 0o600)
	path := filepath.Join(directory, programs[0].Name)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, path); err != nil {
		t.Fatal(err)
	}
	response := get(t, serveFrom(t, directory), hubHost, "/programs/"+programs[0].Name)
	if response.Code == http.StatusOK || strings.Contains(response.Body.String(), "secret") {
		t.Fatalf("%d %s", response.Code, response.Body)
	}
}

func TestAHubWithoutProgramsSaysSo(t *testing.T) {
	t.Parallel()
	for _, path := range []string{"/programs", "/programs/tsyn-linux-amd64", "/install.sh", "/install.ps1"} {
		response := get(t, serveFrom(t, ""), hubHost, path)
		coretest.WantStatus(t, response.Code, http.StatusNotFound)
		if !strings.Contains(response.Body.String(), "TSYN_PROGRAMS_DIR") {
			t.Errorf("%s answers %s", path, response.Body)
		}
	}
	coretest.WantStatus(t, get(t, serveFrom(t, t.TempDir()), hubHost, "/install.sh").Code, http.StatusServiceUnavailable)
}

func TestAnEntryThatCouldChangeTheScriptIsRefused(t *testing.T) {
	t.Parallel()
	valid := program("linux", "amd64", "", "")
	valid.SHA256, valid.SizeBytes = strings.Repeat("a", 64), 1
	if err := (&manifest{Version: "1.2.3", Programs: []Program{valid}}).validate(); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*manifest){
		"a quote in the version":    func(m *manifest) { m.Version = "1'; rm -rf ~; '" },
		"a line in the name":        func(m *manifest) { m.Programs[0].Name = "tsyn-a\ntsyn-b" },
		"a folder in the name":      func(m *manifest) { m.Programs[0].Name = "tsyn-../secret" },
		"a space in the system":     func(m *manifest) { m.Programs[0].OS = "linux amd64" },
		"another processor":         func(m *manifest) { m.Programs[0].Arch = "mips" },
		"a command as the minimum":  func(m *manifest) { m.Programs[0].MinimumSystem = "$(id).0" },
		"a short checksum":          func(m *manifest) { m.Programs[0].SHA256 = "abc" },
		"a checksum with a command": func(m *manifest) { m.Programs[0].SHA256 = "`id`" + strings.Repeat("a", 60) },
	} {
		t.Run(name, func(t *testing.T) {
			changed := manifest{Version: "1.2.3", Programs: []Program{valid}}
			change(&changed)
			if err := changed.validate(); err == nil {
				t.Fatalf("%+v is valid", changed)
			}
		})
	}
}

func TestASignedListGoesOnAsItIs(t *testing.T) {
	t.Parallel()
	directory, described := signedReleaseOf(t, everyProgram())
	response := get(t, serveFrom(t, directory), hubHost, "/programs")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	listed := coretest.Decode[ProgramList](t, response.Body.Bytes())
	if listed.Statement != described.Statement || listed.Signature != described.Signature {
		t.Fatalf("listed %+v", listed)
	}
	if strings.Contains(response.Body.String(), described.PublicKey) {
		t.Fatal("the list names the key that a computer should learn only when it is installed")
	}
}

func TestAHubPassesOnTheListsOfKeys(t *testing.T) {
	t.Parallel()
	directory, described := signedReleaseOf(t, everyProgram())
	first, second := releasetest.NewKey(t), releasetest.NewKey(t)
	described = signed(t, second, described.Programs)
	described.Keys = []ReleaseKeys{ReleaseKeys(first.SignKeys(t, 1, first, second)), ReleaseKeys(first.SignKeys(t, 2, second, first))}
	writeManifest(t, directory, described)
	handler := serveFrom(t, directory)
	listed := coretest.Decode[ProgramList](t, get(t, handler, hubHost, "/programs").Body.Bytes())
	if !slices.Equal(listed.Keys, described.Keys) {
		t.Fatalf("listed %+v", listed.Keys)
	}
	for path, want := range map[string]string{
		"/install.sh":  "\nrelease_key='" + second.Public + "," + first.Public + "'\n",
		"/install.ps1": "\n$release_key = '" + second.Public + "," + first.Public + "'\n",
	} {
		if script := get(t, handler, hubHost, path); !strings.Contains(script.Body.String(), want) {
			t.Errorf("%s starts with %.400s", path, script.Body)
		}
	}
}

func TestAReleaseWithoutASignatureCanStillBeInstalled(t *testing.T) {
	t.Parallel()
	directory, described := signedReleaseOf(t, everyProgram())
	writeManifest(t, directory, manifest{Version: described.Version, Programs: described.Programs})
	handler := serveFrom(t, directory)
	listed := coretest.Decode[ProgramList](t, get(t, handler, hubHost, "/programs").Body.Bytes())
	if listed.Version != described.Version || listed.Statement != "" || listed.Signature != "" {
		t.Fatalf("listed %+v", listed)
	}
	if script := get(t, handler, hubHost, "/install.sh"); !strings.Contains(script.Body.String(), "\nrelease_key=''\n") {
		t.Fatalf("the script starts with %.300s", script.Body)
	}
}

func TestASignatureOfSomethingElseIsRefused(t *testing.T) {
	t.Parallel()
	_, described := signedReleaseOf(t, everyProgram())
	stranger := releasetest.NewKey(t)
	other := signed(t, stranger, described.Programs)
	fewer := signed(t, releasetest.NewKey(t), described.Programs[1:])
	fewer.Programs = described.Programs
	for name, change := range map[string]func(*manifest){
		"a key that is none":         func(m *manifest) { m.PublicKey = "'; id; '" },
		"the key of somebody else":   func(m *manifest) { m.PublicKey = other.PublicKey },
		"no signature":               func(m *manifest) { m.Signature = "" },
		"another version":            func(m *manifest) { m.Version = "1.2.4" },
		"a signature of other files": func(m *manifest) { *m = fewer },
		"a list without its key":     func(m *manifest) { m.Keys = []ReleaseKeys{ReleaseKeys(stranger.SignKeys(t, 1, stranger))} },
		"a list that is none":        func(m *manifest) { m.Keys = []ReleaseKeys{{Statement: "{}"}} },
	} {
		changed := described
		change(&changed)
		if err := changed.validate(); err == nil {
			t.Errorf("%s is valid", name)
		}
	}
}

func TestTheScriptNamesTheHubAsItWasReached(t *testing.T) {
	t.Parallel()
	directory, described := signedReleaseOf(t, everyProgram())
	handler := serveFrom(t, directory)
	for host, want := range map[string][2]string{
		hubHost:                    {"http://hub.example.ts.net:7420", hubDevice},
		"hub.example.ts.net":       {"http://hub.example.ts.net:80", hubDevice},
		"[fd7a:115c:a1e0::1]:7420": {"http://[fd7a:115c:a1e0::1]:7420", hubDevice},
		"127.0.0.1:7420":           {"http://127.0.0.1:7420", ""},
	} {
		shell := get(t, handler, host, "/install.sh")
		coretest.WantStatus(t, shell.Code, http.StatusOK)
		if !strings.HasPrefix(shell.Body.String(), "#!/bin/sh\nhub_url='"+want[0]+"'\nhub_device='"+want[1]+"'\nrelease_key='"+described.PublicKey+"'\nversion='1.2.3'\nprograms='tsyn-") {
			t.Errorf("%s gets %.200s", host, shell.Body)
		}
		powerShell := get(t, handler, host, "/install.ps1")
		coretest.WantStatus(t, powerShell.Code, http.StatusOK)
		for _, line := range []string{"$hub_url = '" + want[0] + "'\n", "$hub_device = '" + want[1] + "'\n", "$release_key = '" + described.PublicKey + "'\n"} {
			if !strings.Contains(powerShell.Body.String(), line) {
				t.Errorf("%s gets no line %s", host, line)
			}
		}
	}
}

func TestAHostThatCouldChangeTheScriptIsRefused(t *testing.T) {
	t.Parallel()
	handler := serveFrom(t, releaseOf(t, everyProgram()))
	for _, host := range []string{"hub.example.ts.net:$(id)", "hub.example.ts.net:0", "hub.example.ts.net:99999", "hub.example.ts.net:80';id;'"} {
		coretest.WantStatus(t, get(t, handler, host, "/install.sh").Code, http.StatusBadRequest)
	}
}
