//go:build darwin || linux

package agent

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheFilesThatAnAnswerNames(t *testing.T) {
	t.Parallel()
	for answer, want := range map[string][]string{
		"See [the plan](notes/plan.md) and [more](<file:///home/me/my notes.markdown>).": {"notes/plan.md", "file:///home/me/my notes.markdown"},
		"It is in `out/report.html`, line [12](/work/a.md:12).":                          {"out/report.html", "/work/a.md"},
		"Open file:///home/me/a.html. Or ~/b.md, or **/tmp/c.md**":                       {"file:///home/me/a.html", "~/b.md", "/tmp/c.md"},
		"`plan.md` and again `plan.md`":                                                  {"plan.md"},
		"[page](docs/plan.htm#costs)":                                                    {"docs/plan.htm#costs"},
		"[site](https://example.com/a.html), `http://localhost:1/a.html`, /a.md.bak":     nil,
		"plan.md without a path, and and/or.mdx":                                         nil,
	} {
		if found := addressesIn(answer); !slices.Equal(found, want) {
			t.Errorf("%q names %q, want %q", answer, found, want)
		}
	}
	if found := addressesIn(strings.Repeat("`a", 100_000)); found != nil {
		t.Fatal("found something in noise")
	}
}

func hasNames(event nodelink.AgentEvent) bool { return len(event.Names) > 0 }

func TestAnAnswerOffersOnlyWhatTheSessionWrote(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	elsewhere, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if output, err := exec.CommandContext(t.Context(), "git", "-C", elsewhere, "init", "repository").CombinedOutput(); err != nil {
		t.Skipf("no repository: %s", output)
	}
	inSession := time.Now().Add(time.Hour)
	places := map[string]string{
		"notes":   written(t, filepath.Join(elsewhere, "notes.md"), "# My notes\n"),
		"page":    written(t, filepath.Join(folder, "plan.html"), plan),
		"old":     written(t, filepath.Join(elsewhere, "old.md"), "# Old"),
		"code":    written(t, filepath.Join(elsewhere, "repository", "README.md"), "# Code"),
		"ignored": written(t, filepath.Join(elsewhere, "repository", "out", "report.md"), "# Report"),
		"ignores": written(t, filepath.Join(elsewhere, "repository", ".gitignore"), "out/\n"),
	}
	for name, path := range places {
		moment := inSession
		if name == "old" {
			moment = time.Now().Add(-time.Hour)
		}
		if err := os.Chtimes(path, moment, moment); err != nil {
			t.Fatal(err)
		}
	}
	answer := "say `" + strings.Join([]string{places["notes"], "plan.html", places["page"], places["old"], places["code"], places["ignored"], filepath.Join(elsewhere, "gone.md")}, "` `") + "`"
	sessionID := b.start(b.request("claude", folder, answer))
	events := b.waitFor(sessionID, "an answer with files", hasNames)
	named := events[slices.IndexFunc(events, hasNames)].Names
	titles := make([]string, 0, len(named))
	for _, file := range named {
		titles = append(titles, file.Title)
	}
	if !slices.Equal(titles, []string{"My notes", "Plan", "Plan", "Report"}) {
		t.Fatalf("the answer offers %q", titles)
	}
	notes := named[0]
	wanted := nodelink.AgentPageWanted{Directory: folder, Address: notes.Address, SessionID: sessionID, Path: notes.Path, Seal: notes.Seal}
	var found nodelink.AgentPageFound
	if err := b.call(nodelink.MethodAgentPage, wanted, &found); err != nil {
		t.Fatal(err)
	}
	if found.Path != places["notes"] || b.hub.contents.content(found.AttachmentID) != "# My notes\n" {
		t.Fatalf("the hub got %+v", found)
	}
	for name, change := range map[string]func(*nodelink.AgentPageWanted){
		"no seal":                  func(wanted *nodelink.AgentPageWanted) { wanted.Seal = "" },
		"the seal of another file": func(wanted *nodelink.AgentPageWanted) { wanted.Path = places["old"] },
		"another session":          func(wanted *nodelink.AgentPageWanted) { wanted.SessionID = "other" },
	} {
		changed := wanted
		change(&changed)
		if err := b.call(nodelink.MethodAgentPage, changed, nil); !nodelink.HasCode(err, nodelink.CodeForbidden) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := os.Remove(places["notes"]); err != nil {
		t.Fatal(err)
	}
	linked(t, places["old"], places["notes"])
	if err := b.call(nodelink.MethodAgentPage, wanted, nil); !nodelink.HasCode(err, nodelink.CodeForbidden) {
		t.Errorf("a link in the place of the file is followed: %v", err)
	}
}

func TestASealOutlivesTheProgram(t *testing.T) {
	t.Parallel()
	state, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = state.Close() }()
	var before, after nameSeals
	first := before.of(state, "session", "/a.md")
	if first != after.of(state, "session", "/a.md") || first == after.of(state, "session", "/b.md") {
		t.Fatal("the seal changed with the program, or fits another file")
	}
}
