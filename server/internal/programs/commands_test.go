package programs

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

func TestTheCommandsAreThoseOfTheHubScript(t *testing.T) {
	script, err := os.ReadFile("../../../deploy/hub.sh")
	if err != nil {
		t.Fatal(err)
	}
	values := strings.NewReplacer("$address", "100.64.0.1", "$device", hubDevice, "$hub", "http://100.64.0.1:7420", "\\$", "$")
	inScript := func(line string) string {
		found := regexp.MustCompile(line).FindStringSubmatch(string(script))
		if found == nil {
			t.Fatalf("hub.sh has no line like %s", line)
		}
		return values.Replace(found[1])
	}
	answer := get(t, serveFrom(t, releaseOf(t, everyProgram())), "hub.example.ts.net:7420", "/install-commands")
	var commands Commands
	if err := json.Unmarshal(answer.Body.Bytes(), &commands); err != nil || answer.Code != http.StatusOK {
		t.Fatalf("%d %s, %v", answer.Code, answer.Body, err)
	}
	if want := inScript(`(?m)^  (PATH=.*\| sh)$`); commands.Unix != want {
		t.Errorf("the hub says\n%s\nand hub.sh\n%s", commands.Unix, want)
	}
	if want := inScript(`(?m)^  (tailscale .*\})$`); commands.Windows != want {
		t.Errorf("the hub says\n%s\nand hub.sh\n%s", commands.Windows, want)
	}
}

func TestThereAreNoCommandsForAnAddressThatOnlyWorksHere(t *testing.T) {
	served := releaseOf(t, everyProgram())
	if answer := get(t, serveFrom(t, served), "127.0.0.1:7420", "/install-commands"); answer.Code != http.StatusConflict {
		t.Errorf("status = %d, want %d", answer.Code, http.StatusConflict)
	}
	if answer := get(t, serveFrom(t, ""), "hub.example.ts.net:7420", "/install-commands"); answer.Code != http.StatusNotFound {
		t.Errorf("status = %d without programs, want %d", answer.Code, http.StatusNotFound)
	}
}

func TestTheCommandRunsNothingOfAnotherDevice(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("this is the command for a shell")
	}
	answer := get(t, serveFrom(t, releaseOf(t, everyProgram())), "hub.example.ts.net:7420", "/install-commands")
	var commands Commands
	if err := json.Unmarshal(answer.Body.Bytes(), &commands); err != nil {
		t.Fatal(err)
	}
	const unknown = "is not logged in to the account of your hub"
	for _, test := range []struct{ described, status, says string }{
		{`"StableID": "` + hubDevice + `"`, "exit 0", "it runs"},
		{`"StableID":"` + hubDevice + `"`, "exit 0", "it runs"},
		{`"StableID": "nOTHER", "Name": "` + hubDevice + `.ts.net."`, "exit 0", unknown},
		{`"StableID": "nOTHER", "DisplayName": "` + hubDevice + `"`, "exit 0", unknown},
		{`"StableID": "` + hubDevice + `2"`, "exit 0", unknown},
		{`"StableID": "` + hubDevice + `"`, "exit 1", "is not connected"},
	} {
		tools := t.TempDir()
		for name, script := range map[string]string{
			"tailscale": "[ \"$1\" != status ] || " + test.status + "\ncat <<'WHO'\n{ \"Node\": { " + test.described + " } }\nWHO\n",
			"curl":      "echo 'echo it runs'\n",
		} {
			if err := os.WriteFile(filepath.Join(tools, name), []byte("#!/bin/sh\n"+script), 0o700); err != nil {
				t.Fatal(err)
			}
		}
		command := exec.CommandContext(t.Context(), "sh", "-c", commands.Unix)
		command.Env = append(os.Environ(), "PATH="+tools+":"+os.Getenv("PATH"))
		said, _ := command.CombinedOutput()
		if !strings.Contains(string(said), test.says) || (test.says != "it runs" && strings.Contains(string(said), "it runs")) {
			t.Errorf("a device with %s and %s: it says\n%s\nwant %q", test.described, test.status, said, test.says)
		}
	}
}
