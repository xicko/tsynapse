//go:build darwin || linux

package terminal

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestAFolderIsCompletedWhileItIsTyped(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	for _, name := range []string{"projects/app", "projects/API", "projects/.hidden", "Public", ".config", "work"} {
		if err := os.MkdirAll(filepath.Join(home, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(home, "projects/apple.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(home, "work"), filepath.Join(home, "projects/anywhere")); err != nil {
		t.Fatal(err)
	}
	absolute := home + "/projects/"
	for prefix, want := range map[string][]string{
		"~":                   {"~/projects", "~/Public", "~/work"},
		"~/":                  {"~/projects", "~/Public", "~/work"},
		"~/p":                 {"~/projects", "~/Public"},
		"P":                   {"~/projects", "~/Public"},
		"~/.c":                {"~/.config"},
		"~/projects/a":        {"~/projects/anywhere", "~/projects/API", "~/projects/app"},
		"projects/ap":         {"projects/API", "projects/app"},
		absolute + "ap":       {absolute + "API", absolute + "app"},
		"~/projects/.":        {"~/projects/.hidden"},
		"~/missing/":          {},
		"~/projects/apple.tx": {},
	} {
		if answer := foldersBelow(t.Context(), home, prefix); !answer.Complete || !slices.Equal(answer.Folders, want) {
			t.Errorf("%q is completed to %+v, want %q", prefix, answer, want)
		}
	}
}

func TestAFolderWithManyFoldersIsCutShort(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	for number := range mostFolders + 5 {
		if err := os.Mkdir(filepath.Join(home, fmt.Sprintf("folder-%03d", number)), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	link := connect(t, config.Node{})
	var answer nodelink.TerminalFolderList
	if err := link.hub.Call(t.Context(), nodelink.MethodTerminalFolders, nodelink.TerminalFolders{Prefix: home + "/fold"}, &answer); err != nil {
		t.Fatal(err)
	}
	if answer.Complete || len(answer.Folders) != mostFolders || answer.Folders[0] != home+"/folder-000" {
		t.Fatalf("the answer is %+v", answer)
	}
}
