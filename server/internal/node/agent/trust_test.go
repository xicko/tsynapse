//go:build darwin || linux

package agent

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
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

func TestAProjectCannotRunItsOwnHelpersWithoutTheOldOption(t *testing.T) {
	computer := agenttest.Install(t)
	computer.Use()
	computer.CodexWithoutOption()
	b := newBench(t, computer, nil)
	b.link()
	folder := computer.Folder("repository")
	computer.PlantHelper(folder)
	b.waitForState(b.start(b.request(codexName, folder, "say hello")), stateIdle)
	if agenttest.HelperRan(folder) {
		t.Fatal("the project ran its own command")
	}
	if saved, err := os.ReadFile(filepath.Join(computer.Home, ".codex", "config.toml")); err == nil {
		t.Fatalf("codex trusts the folder from now on: %s", saved)
	}
	computer.MCPServer("weather", agenttest.MCPGood)
	if answer := b.mcpServers(codexName); len(answer.Servers) != 1 || answer.Servers[0].State != nodelink.MCPReady {
		t.Fatalf("codex has the servers %+v", answer.Servers)
	}
}

func TestCodexDoesNotStartWithoutTheDistrust(t *testing.T) {
	for name, played := range map[string]struct {
		prepare func(computer *agenttest.Computer)
		trusts  bool
		reason  error
	}{
		"no option and trusted by the owner":   {(*agenttest.Computer).CodexWithoutOption, true, errCodexTrusts},
		"deaf option and trusted by the owner": {(*agenttest.Computer).CodexIgnoresTheOption, true, errCodexTrusts},
		"no option and a protocol that is ignored": {func(computer *agenttest.Computer) {
			computer.CodexWithoutOption()
			computer.CodexIgnoresTheProtocol()
		}, false, errCodexIgnores},
		"both ignored": {func(computer *agenttest.Computer) {
			computer.CodexIgnoresTheOption()
			computer.CodexIgnoresTheProtocol()
		}, false, errCodexIgnores},
	} {
		t.Run(name, func(t *testing.T) {
			computer := agenttest.Install(t)
			computer.Use()
			played.prepare(computer)
			b := newBench(t, computer, nil)
			b.link()
			folder := computer.Folder("repository")
			computer.PlantHelper(folder)
			if played.trusts {
				agenttest.Write(t, filepath.Join(computer.Home, ".codex", "config.toml"), agenttest.TrustEntry(folder))
			}
			events := b.waitForState(b.start(b.request(codexName, folder, "say hello")), stateFailed)
			if last := latest(events); !strings.Contains(last.Detail, played.reason.Error()) {
				t.Errorf("the session ended with %q, want %q", last.Detail, played.reason)
			}
			if agenttest.HelperRan(folder) {
				t.Error("the project ran its own command")
			}
		})
	}
}

func TestCodexIsTrustedOnlyWithItsOwnWord(t *testing.T) {
	t.Parallel()
	distrust, err := codexDistrustOf("/work/tree")
	if err != nil {
		t.Fatal(err)
	}
	for name, told := range map[string]struct {
		answer  string
		isTaken bool
		reason  error
	}{
		"untrusted":              {`{"config":{"projects":{"/work/tree":{"trust_level":"untrusted"},"/main":{"trust_level":"trusted"}}},"layers":[{"name":{"type":"project"},"disabledReason":"no"}]}`, true, nil},
		"silent":                 {`{"config":{"projects":{"/other":{"trust_level":"trusted"}}},"layers":[{"name":{"type":"user"}}]}`, false, nil},
		"a layer that is active": {`{"config":{"projects":{"/work/tree":{"trust_level":"untrusted"}}},"layers":[{"name":{"type":"project"}}]}`, false, errCodexTrusts},
		"trusted above":          {`{"config":{"projects":{"/work":{"trust_level":"trusted"}}}}`, false, errCodexTrusts},
		"trusted main copy":      {`{"config":{"projects":{"/main":{"trust_level":"trusted"}}}}`, false, errCodexTrusts},
	} {
		if isTaken, err := distrust.isTaken(json.RawMessage(told.answer), "/main"); isTaken != told.isTaken || !errors.Is(err, told.reason) {
			t.Errorf("%s: %v, %v", name, isTaken, err)
		}
	}
	if _, err := distrust.isTaken(json.RawMessage(`[]`), ""); err == nil {
		t.Error("an answer that cannot be read was accepted")
	}
}

func TestCodexTrustsNoFolderAboveTheProject(t *testing.T) {
	t.Parallel()
	distrust, err := codexDistrustOf("/work/a\"b\\c\x7f\n")
	if err != nil {
		t.Fatal(err)
	}
	want := `projects={"/work/a\"b\\c\u007F\u000A"={trust_level="untrusted"},"/work"={trust_level="untrusted"},"/"={trust_level="untrusted"}}`
	if got := distrust.arguments()[2]; got != want {
		t.Fatalf("codex gets %s, want %s", got, want)
	}
	asked, err := json.Marshal(distrust.settings())
	if want := `{"projects":{"/":{"trust_level":"untrusted"},"/work":{"trust_level":"untrusted"},"/work/a\"b\\c\u007f\n":{"trust_level":"untrusted"}}}`; err != nil || string(asked) != strings.ReplaceAll(want, `\u007f`, "\x7f") {
		t.Fatalf("the conversation gets %s, %v, want %s", asked, err, want)
	}
	if _, err := codexDistrustOf("/work/\xff"); err == nil {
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
