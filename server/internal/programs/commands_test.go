package programs

import (
	"encoding/json"
	"net/http"
	"os"
	"regexp"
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
	if want := inScript(`(?m)^  (tailscale .*\| sh)$`); commands.Unix != want {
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
