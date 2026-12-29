//go:build darwin || linux

package agent

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) instructions(directory string) map[string]nodelink.AgentInstructionFile {
	b.t.Helper()
	var answer nodelink.AgentInstructions
	if err := b.call(nodelink.MethodAgentInstructions, nodelink.AgentInstructionsWanted{Directory: directory}, &answer); err != nil {
		b.t.Fatal(err)
	}
	files := map[string]nodelink.AgentInstructionFile{}
	for _, file := range answer.Files {
		name := file.Name
		if file.Personal {
			name = "personal " + name
		}
		files[name] = file
	}
	return files
}

func (b *bench) saveInstructions(change nodelink.AgentInstructionsChange) bool {
	b.t.Helper()
	var answer nodelink.AgentInstructionsSaved
	if err := b.call(nodelink.MethodAgentSaveInstructions, change, &answer); err != nil {
		b.t.Fatal(err)
	}
	return answer.Saved
}

func wantContent(t *testing.T, path, want string) {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != want {
		t.Fatalf("%s holds %q", filepath.Base(path), content)
	}
}

func wantFiles(t *testing.T, folder string, want ...string) {
	t.Helper()
	entries, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if !slices.Equal(names, want) {
		t.Fatalf("the folder holds %q", names)
	}
}

func TestInstructionsAreReadAndSaved(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	path := filepath.Join(folder, "CLAUDE.md")
	agenttest.Write(t, path, "\uFEFFUse tabs.\r\n")
	if err := os.Chmod(path, 0o640); err != nil {
		t.Fatal(err)
	}
	found := b.instructions(folder)
	if len(found) != 2 || found["CLAUDE.md"].Text != "Use tabs.\n" || found["AGENTS.md"].Version != "" || found["AGENTS.md"].Obstacle != "" {
		t.Fatalf("the computer told %+v", found)
	}
	if !b.saveInstructions(nodelink.AgentInstructionsChange{Directory: folder, Name: "CLAUDE.md", Version: found["CLAUDE.md"].Version, Text: "Use spaces.\nAlways.\n"}) {
		t.Fatal("the change was not saved")
	}
	wantContent(t, path, "\uFEFFUse spaces.\r\nAlways.\r\n")
	if details, err := os.Stat(path); err != nil || details.Mode().Perm() != 0o640 {
		t.Fatalf("the file is %v, %v", details, err)
	}
	if !b.saveInstructions(nodelink.AgentInstructionsChange{Directory: folder, Name: "AGENTS.md", Text: "Be brief.\n"}) {
		t.Fatal("the new file was not saved")
	}
	wantContent(t, filepath.Join(folder, "AGENTS.md"), "Be brief.\n")
	wantFiles(t, folder, "AGENTS.md", "CLAUDE.md")
}

func TestInstructionsThatChangedMeanwhileStay(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	path := filepath.Join(folder, "CLAUDE.md")
	agenttest.Write(t, path, "first")
	read := b.instructions(folder)["CLAUDE.md"].Version
	agenttest.Write(t, path, "written by an agent")
	for _, version := range []string{read, ""} {
		if b.saveInstructions(nodelink.AgentInstructionsChange{Directory: folder, Name: "CLAUDE.md", Version: version, Text: "mine"}) {
			t.Fatal("a change of an agent was overwritten")
		}
	}
	wantContent(t, path, "written by an agent")
	if b.saveInstructions(nodelink.AgentInstructionsChange{Directory: folder, Name: "AGENTS.md", Version: read, Text: "mine"}) {
		t.Fatal("a file that was deleted meanwhile came back")
	}
	wantFiles(t, folder, "CLAUDE.md")
}

func TestPersonalInstructionsNeedTheirProgram(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	if found := b.instructions(""); len(found) != 0 {
		t.Fatalf("the computer told %+v", found)
	}
	path := filepath.Join(b.computer.Home, claudeName, "CLAUDE.md")
	agenttest.Write(t, path, "Answer in short sentences.")
	found := b.instructions("")
	if len(found) != 1 || found["personal CLAUDE.md"].Text != "Answer in short sentences." {
		t.Fatalf("the computer told %+v", found)
	}
	if !b.saveInstructions(nodelink.AgentInstructionsChange{Name: "CLAUDE.md", Version: found["personal CLAUDE.md"].Version, Text: ""}) {
		t.Fatal("the change was not saved")
	}
	wantContent(t, path, "")
}

func TestInstructionsNeverLeadOutOfTheFolders(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	outside := filepath.Join(t.TempDir(), "private.md")
	agenttest.Write(t, outside, secret)
	b.computer.Link("app/CLAUDE.md", outside)
	agenttest.Write(t, filepath.Join(folder, ".env"), secret)
	b.computer.Link("app/AGENTS.md", ".env")
	found := b.instructions(folder)
	if found["CLAUDE.md"].Obstacle != nodelink.InstructionsElsewhere || found["AGENTS.md"].Obstacle != nodelink.InstructionsUnreadable {
		t.Fatalf("the computer told %+v", found)
	}
	for _, name := range instructionNames {
		if found[name].Text != "" {
			t.Fatalf("%s gave away what it leads to", name)
		}
		if err := b.call(nodelink.MethodAgentSaveInstructions, nodelink.AgentInstructionsChange{Directory: folder, Name: name, Text: "mine"}, nil); err == nil {
			t.Fatalf("%s was written through its link", name)
		}
	}
	wantContent(t, outside, secret)
	err := b.call(nodelink.MethodAgentInstructions, nodelink.AgentInstructionsWanted{Directory: filepath.Dir(outside)}, nil)
	if !nodelink.HasCode(err, nodelink.CodeForbidden) {
		t.Fatalf("a folder outside was answered with %v", err)
	}
	for _, name := range []string{"../CLAUDE.md", ".env", ""} {
		if err := b.call(nodelink.MethodAgentSaveInstructions, nodelink.AgentInstructionsChange{Directory: folder, Name: name, Text: "mine"}, nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Fatalf("the name %q was answered with %v", name, err)
		}
	}
}

func TestALinkBetweenInstructionsStays(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	agenttest.Write(t, filepath.Join(folder, "AGENTS.md"), "one")
	b.computer.Link("app/CLAUDE.md", "AGENTS.md")
	found := b.instructions(folder)
	if found["CLAUDE.md"].Path != found["AGENTS.md"].Path || found["CLAUDE.md"].Text != "one" {
		t.Fatalf("the computer told %+v", found)
	}
	if !b.saveInstructions(nodelink.AgentInstructionsChange{Directory: folder, Name: "CLAUDE.md", Version: found["CLAUDE.md"].Version, Text: "two"}) {
		t.Fatal("the change was not saved")
	}
	wantContent(t, filepath.Join(folder, "AGENTS.md"), "two")
	if to, err := os.Readlink(filepath.Join(folder, "CLAUDE.md")); err != nil || to != "AGENTS.md" {
		t.Fatalf("the link leads to %q, %v", to, err)
	}
}

func TestInstructionsThatDoNotFitAreNamed(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	folder := b.computer.Folder("app")
	agenttest.Write(t, filepath.Join(folder, "CLAUDE.md"), strings.Repeat("a", nodelink.InstructionsLimit+1))
	b.computer.Link("app/AGENTS.md", "nowhere.md")
	found := b.instructions(folder)
	if found["CLAUDE.md"].Obstacle != nodelink.InstructionsLarge || found["AGENTS.md"].Obstacle != nodelink.InstructionsUnreadable {
		t.Fatalf("the computer told %+v", found)
	}
}
