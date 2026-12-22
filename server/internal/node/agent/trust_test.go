//go:build darwin || linux

package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

func TestAProjectCannotRunItsOwnHelpers(t *testing.T) {
	computer := agenttest.Install(t)
	computer.Use()
	b := newBench(t, computer, nil)
	b.link()
	repository := computer.Folder("repository")
	inside := computer.Folder(`repository/odd "name" \ [x]={y},`)
	computer.PlantHelper(repository)
	computer.PlantHelper(inside)
	settings := filepath.Join(computer.Home, ".codex", "config.toml")
	if err := os.MkdirAll(filepath.Dir(settings), 0o700); err != nil {
		t.Fatal(err)
	}
	owners := agenttest.TrustEntry(repository)
	if err := os.WriteFile(settings, []byte(owners), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, policy := range []string{policyEdit, policyAsk, policyReadOnly} {
		request := b.request(codexName, inside, "say hello")
		request.ApprovalPolicy = policy
		b.waitForState(b.start(request), stateIdle)
		if agenttest.HelperRan(inside) {
			t.Fatalf("%s: the project ran its own command", policy)
		}
	}
	if saved, err := os.ReadFile(settings); err != nil || string(saved) != owners {
		t.Fatalf("the owner's settings changed to %q, %v", saved, err)
	}
}

func TestCodexTrustsNoFolderAboveTheProject(t *testing.T) {
	t.Parallel()
	got, err := codexDistrust("/work/a\"b\\c\x7f\n")
	want := `projects={"/work/a\"b\\c\u007F\u000A"={trust_level="untrusted"},"/work"={trust_level="untrusted"},"/"={trust_level="untrusted"}}`
	if err != nil || got != want {
		t.Fatalf("codexDistrust() = %s, %v, want %s", got, err, want)
	}
	if _, err := codexDistrust("/work/\xff"); err == nil {
		t.Fatal("a folder that cannot be named was accepted")
	}
}

func TestReadOnlyHoldsAgainstTheUsersOwnRules(t *testing.T) {
	computer := agenttest.Install(t)
	computer.Use()
	rules := filepath.Join(computer.Home, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(rules), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rules, []byte(`{"permissions":{"allow":["Bash","Edit","Agent","mcp__files__write"]}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	b := newBench(t, computer, nil)
	b.link()
	tools := []string{"Bash", "Edit", "Agent", "mcp__files__write", "Read"}
	var script []string
	for _, tool := range tools {
		script = append(script, "use "+tool+" {}")
	}
	for _, policy := range []string{policyReadOnly, policyAsk} {
		folder := computer.Folder(policy)
		request := b.request(claudeName, folder, strings.Join(script, "\n"))
		request.ApprovalPolicy = policy
		b.waitForState(b.start(request), stateIdle)
		for _, tool := range tools {
			if used, want := agenttest.Used(t, folder, tool), policy == policyAsk || tool == "Read"; used != want {
				t.Errorf("%s: %s was used = %v, want %v", policy, tool, used, want)
			}
		}
	}
	if asked := b.hub.requests(); len(asked) != 0 {
		t.Fatalf("a tool that the user allows asked %+v", asked)
	}
}
