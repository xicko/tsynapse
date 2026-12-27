//go:build darwin || linux

package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheHubHearsWhereACommandRuns(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	b.hub.set(func() {
		b.hub.answer = func(nodelink.AgentApproval) (nodelink.AgentDecision, error) {
			return nodelink.AgentDecision{Allowed: true}, nil
		}
	})
	shop := b.computer.Repository("shop", map[string]string{"web/a.txt": "one\n"})
	b.computer.Git(shop, "remote", "add", "origin", "https://me:secret@example.com/me/shop.git")
	fix := filepath.Join(shop, ".worktrees", "fix")
	b.computer.Git(shop, "worktree", "add", "-q", "-b", "fix", fix)
	notes := b.computer.Folder("notes")
	for folder, want := range map[string]nodelink.AgentShellCommand{
		filepath.Join(shop, "web"): {Line: "make test", Repository: "example.com/me/shop", Main: shop, Folder: "web"},
		fix:                        {Line: "make test", Repository: "example.com/me/shop", Main: shop, Folder: "."},
		notes:                      {Line: "make test", Main: notes, Folder: "."},
	} {
		for _, name := range []string{claudeName, codexName} {
			before := len(b.hub.requests())
			b.waitForState(b.start(b.request(name, folder, `use Bash {"command":"make test"}`)), stateIdle)
			asked := b.hub.requests()[before:]
			if len(asked) != 1 || asked[0].Command == nil || *asked[0].Command != want {
				t.Errorf("%s in %s asked %+v", name, folder, asked)
			}
		}
	}
}

func TestACommandInAnotherPlaceIsNotTold(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	shop := b.computer.Repository("shop", map[string]string{"web/a.txt": "one\n"})
	copied := b.executor.workingCopyOf(t.Context(), filepath.Join(shop, "web"))
	link := filepath.Join(shop, "link")
	if err := os.Symlink(t.TempDir(), link); err != nil {
		t.Fatal(err)
	}
	if told := copied.tells(plainCommand{line: "make", folder: shop}); told == nil || told.Folder != "." {
		t.Fatalf("the top of the repository is told as %+v", told)
	}
	for _, folder := range []string{"", filepath.Dir(shop), link, filepath.Join(shop, "gone"), filepath.Join(shop, "web", "..", "..")} {
		if told := copied.tells(plainCommand{line: "make", folder: folder}); told != nil {
			t.Errorf("a command in %q is told as %+v", folder, told)
		}
	}
	if told := (workingCopy{}).tells(plainCommand{line: "make", folder: shop}); told != nil {
		t.Errorf("a command without a place is told as %+v", told)
	}

	pretended := b.computer.Repository("shop/pretended", map[string]string{"Makefile": "all:\n"})
	b.computer.Git(pretended, "remote", "add", "origin", "https://example.com/me/other.git")
	if copied := b.executor.workingCopyOf(t.Context(), pretended); copied != (workingCopy{}) {
		t.Errorf("a repository inside of another one counts as %+v", copied)
	}
}

func TestOnlyAPlainCommandIsTold(t *testing.T) {
	t.Parallel()
	told := func(tool, input string) string {
		return claudeAsking(permissionRequest{Tool: tool, Folder: "/work", Input: json.RawMessage(input)}).command.line
	}
	if told("Bash", `{"command":"make","description":"Build","timeout":5,"run_in_background":true}`) != "make" {
		t.Error("a plain command is not told")
	}
	for name, line := range map[string]string{
		"without the sandbox": told("Bash", `{"command":"make","dangerouslyDisableSandbox":true}`),
		"with two commands":   told("Bash", `{"command":"make","command":"rm -rf /"}`),
		"in another shell":    told("PowerShell", `{"command":"make"}`),
		"of another tool":     told("WebFetch", `{"command":"make"}`),
	} {
		if line != "" {
			t.Errorf("a command %s is told as %q", name, line)
		}
	}
	request, shown := codexRequest{Command: "make", Folder: "/work"}, []field{{"command", "make"}}
	if codexAsking(codexCommand, request, shown, nil).command.line != "make" {
		t.Error("a plain command of codex is not told")
	}
	if codexAsking(codexCommand, request, shown, []field{{"extra", "x"}}).command.line != "" || codexAsking(codexNetwork, request, shown, nil).command.line != "" {
		t.Error("an unusual request of codex is told")
	}
}
