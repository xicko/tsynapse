//go:build darwin || linux

package agent

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheFoldersWithRepositoriesAreListed(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	app := b.computer.Folder("clients/app")
	for _, folder := range []string{app, b.computer.Home} {
		if err := os.MkdirAll(filepath.Join(folder, ".git"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	b.computer.Folder("notes")
	b.computer.Link("elsewhere", b.computer.Home)
	var answer nodelink.AgentFolders
	if err := b.call(nodelink.MethodAgentFolders, struct{}{}, &answer); err != nil {
		t.Fatal(err)
	}
	if !answer.Complete || !slices.Equal(answer.Roots, []string{b.computer.Root}) || len(answer.Folders) != 1 || answer.Folders[0].Path != app {
		t.Fatalf("the folders are %+v", answer)
	}
	if answer.Folders[0].ChangedAt.IsZero() {
		t.Fatal("the folder does not say when it changed")
	}
	b.waitForState(b.start(b.request(claudeName, answer.Folders[0].Path, "say hi")), stateIdle)
}

func TestTheModelsOfEachAgentAreListed(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	var answer nodelink.AgentProviders
	if err := b.call(nodelink.MethodAgentList, struct{}{}, &answer); err != nil {
		t.Fatal(err)
	}
	want := map[string][]nodelink.AgentModel{
		claudeName: {{ID: "fable", Name: "Fable"}, {ID: "opus", Name: "Opus"}, {ID: "sonnet", Name: "Sonnet"}, {ID: "haiku", Name: "Haiku"}},
		codexName:  {{ID: "gpt-fake", Name: "GPT Fake"}},
	}
	for _, provider := range answer.Providers {
		if !slices.Equal(provider.Models, want[provider.Name]) {
			t.Errorf("%s offers %+v", provider.Name, provider.Models)
		}
	}
	older, err := (claude{}).models(t.Context(), "", "2.1.169")
	if err != nil || slices.ContainsFunc(older, func(model nodelink.AgentModel) bool { return model.ID == "fable" }) {
		t.Fatalf("an older Claude Code offers %+v, %v", older, err)
	}
}
