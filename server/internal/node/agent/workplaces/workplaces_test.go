package workplaces

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	first  = "11111111-1111-4111-8111-111111111111"
	second = "22222222-2222-4222-8222-222222222222"
	folder = "/projects/shop/.worktrees/cart"
)

type computer struct {
	t     *testing.T
	homes map[string]string
}

func newComputer(t *testing.T) *computer {
	t.Helper()
	return &computer{t: t, homes: map[string]string{Claude: t.TempDir(), Codex: t.TempDir()}}
}

func (c *computer) add(provider, name string, lines ...string) string {
	c.t.Helper()
	path := filepath.Join(c.homes[provider], filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		c.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		c.t.Fatal(err)
	}
	return path
}

func (c *computer) workedIn(folders ...Place) map[string][]string {
	c.t.Helper()
	found, err := WorkedIn(c.t.Context(), c.homes, folders)
	if err != nil {
		c.t.Fatal(err)
	}
	return found
}

func TestAConversationThatWorkedInAFolderIsFound(t *testing.T) {
	t.Parallel()
	for name, one := range map[string]struct {
		provider, line string
		isFound        bool
	}{
		"its folder":             {Claude, `{"type":"user","cwd":"` + folder + `","message":{"content":"go on"}}`, true},
		"a folder below":         {Claude, `{"type":"user","cwd":"` + folder + `/server","message":{"content":"go on"}}`, true},
		"a command":              {Claude, `{"type":"assistant","cwd":"/projects/shop","message":{"content":[{"type":"tool_use","input":{"command":"cd ` + folder + ` && make"}}]}}`, true},
		"a short path":           {Claude, `{"type":"assistant","cwd":"/projects/shop","message":{"content":[{"type":"tool_use","input":{"command":"git -C .worktrees/cart status"}}]}}`, true},
		"a list that it read":    {Claude, `{"type":"user","cwd":"/projects/shop","message":{"content":[{"type":"tool_result","content":"` + folder + ` 1a2b3c4"}]}}`, false},
		"a folder like it":       {Claude, `{"type":"assistant","cwd":"/projects/shop/.worktrees/cart-2","message":{"content":".worktrees/cart_old"}}`, false},
		"the main folder":        {Claude, `{"type":"assistant","cwd":"/projects/shop","message":{"content":"done"}}`, false},
		"a line that is cut":     {Claude, `{"type":"assistant","cwd":"` + folder, true},
		"the folder of Codex":    {Codex, `{"type":"turn_context","payload":{"cwd":"` + folder + `"}}`, true},
		"a command of Codex":     {Codex, `{"type":"response_item","payload":{"type":"function_call","arguments":"{\"workdir\":\"` + folder + `\"}"}}`, true},
		"a list that Codex read": {Codex, `{"type":"response_item","payload":{"type":"function_call_output","output":"` + folder + ` 1a2b3c4"}}`, false},
		"a message to Codex":     {Codex, `{"type":"response_item","payload":{"type":"message","role":"user","content":[{"text":"see ` + folder + `"}]}}`, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newComputer(t)
			file := "projects/shop/" + first + ".jsonl"
			if one.provider == Codex {
				file = "sessions/2026/12/26/rollout-2026-12-26T10-00-00-" + first + ".jsonl"
			}
			c.add(one.provider, file, `{"type":"other"}`, one.line)
			var want []string
			if one.isFound {
				want = []string{first}
			}
			if got := c.workedIn(Place{Folder: folder})[folder]; !slices.Equal(got, want) {
				t.Fatalf("the conversations are %q, want %q", got, want)
			}
		})
	}
}

func TestAConversationOfCodexThatWentBackKeepsItsName(t *testing.T) {
	t.Parallel()
	c := newComputer(t)
	c.add(Codex, "sessions/2026/12/26/rollout-2026-12-26T10-00-00-"+first+"_"+second+".jsonl", `{"type":"turn_context","payload":{"cwd":"`+folder+`"}}`)
	if got := c.workedIn(Place{Folder: folder})[folder]; !slices.Equal(got, []string{first}) {
		t.Fatalf("the conversations are %q", got)
	}
}

func TestAHelperCountsAsItsConversation(t *testing.T) {
	t.Parallel()
	c := newComputer(t)
	c.add(Claude, "projects/shop/"+first+".jsonl", `{"type":"assistant","cwd":"/projects/shop"}`)
	c.add(Claude, "projects/shop/"+first+"/subagents/agent-1.jsonl", `{"type":"user","cwd":"`+folder+`"}`)
	c.add(Claude, "projects/shop/"+first+"/tool-results/one.txt", folder)
	c.add(Claude, "projects/shop/"+second+".jsonl", `{"type":"assistant","cwd":"/projects/shop/.worktrees/other"}`)
	other := "/projects/shop/.worktrees/other"
	found := c.workedIn(Place{Folder: folder}, Place{Folder: other}, Place{Folder: "/projects/none/x"})
	if len(found) != 2 || !slices.Equal(found[folder], []string{first}) || !slices.Equal(found[other], []string{second}) {
		t.Fatalf("the conversations are %q", found)
	}
}

func TestAConversationThatEndedBeforeTheFolderIsNotRead(t *testing.T) {
	t.Parallel()
	c := newComputer(t)
	file := c.add(Claude, "projects/shop/"+first+".jsonl", `{"type":"user","cwd":"`+folder+`"}`)
	made := time.Now().Add(-time.Hour)
	if err := os.Chtimes(file, made, made); err != nil {
		t.Fatal(err)
	}
	if got := c.workedIn(Place{Folder: folder, Since: made.Add(time.Minute)}); len(got) != 0 {
		t.Fatalf("an older conversation counts: %q", got)
	}
	if got := c.workedIn(Place{Folder: folder, Since: made.Add(-time.Minute)}); len(got) != 1 {
		t.Fatalf("a newer conversation does not count: %q", got)
	}
}

func TestANameThatCannotBeSearchedIsSaid(t *testing.T) {
	t.Parallel()
	c := newComputer(t)
	if _, err := WorkedIn(t.Context(), c.homes, []Place{{Folder: "/projects/größe"}}); err == nil {
		t.Fatal("nobody says that this name cannot be found in a conversation")
	}
}

func TestAConversationThatCannotBeReadIsSaid(t *testing.T) {
	t.Parallel()
	if os.Getuid() <= 0 {
		t.Skip("this user may read everything")
	}
	c := newComputer(t)
	file := c.add(Claude, "projects/shop/"+first+".jsonl", `{"type":"user"}`)
	if err := os.Chmod(file, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := WorkedIn(t.Context(), c.homes, []Place{{Folder: folder}}); err == nil {
		t.Fatal("nobody says that a conversation was not read")
	}
}

func TestAComputerWithoutConversationsHasNone(t *testing.T) {
	t.Parallel()
	homes := map[string]string{Claude: filepath.Join(t.TempDir(), "none"), Codex: filepath.Join(t.TempDir(), "none")}
	if found, err := WorkedIn(t.Context(), homes, []Place{{Folder: folder}}); err != nil || len(found) != 0 {
		t.Fatalf("the conversations are %q, %v", found, err)
	}
}
