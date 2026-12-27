package projects

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func all(context.Context, string) bool { return true }

func write(t *testing.T, folder string, files map[string]string) string {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(folder, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return folder
}

func linesOf(project nodelink.TerminalProject) []string {
	lines := make([]string, 0, len(project.Tasks))
	for _, task := range project.Tasks {
		lines = append(lines, task.Line)
	}
	return lines
}

func TestAProjectNamesItsCommands(t *testing.T) {
	t.Parallel()
	for name, one := range map[string]struct {
		files map[string]string
		lines []string
	}{
		"scripts": {
			map[string]string{"package.json": `{"packageManager":"pnpm@12.0.0","scripts":{
				"test":"vitest","pretest":"tsc","prepare":"husky","preview":"vite preview","test:e2e":"playwright",
				"--help":"x","a b":"x","$(reboot)":"x","a;b":"x"}}`},
			[]string{"pnpm run preview", "pnpm run test", "pnpm run test:e2e"},
		},
		"phony targets": {
			map[string]string{"Makefile": ".PHONY: all \\\n clean\nCC := gcc\nURL = http://example.com\nall: app\n\t$(CC) main.c\napp: main.c\n%.o: %.c\n\tcc $<\nclean::\n\t@rm -rf out\n"},
			[]string{"make all", "make clean"},
		},
		"plain targets": {
			map[string]string{"Makefile": "build test: main.go\r\n\tgo build\r\nout/app: x\r\nmain.o: y\r\n"},
			[]string{"make build", "make test"},
		},
		"recipes": {
			map[string]string{"justfile": "alias b := build\nport := \"80\"\n\n@build: lint\n  go build\n\nlint:\n  go vet\n\ndeploy place:\n  ./deploy {{place}}\n\n[private]\nhelper:\n  true\n\n_hidden:\n  true\n\n[confirm(\"Sure?\")]\nwipe:\n  rm -rf data\n\n[group('x')]\nserve:\n  go run .\n"},
			[]string{"just build", "just lint", "just serve"},
		},
		"services": {
			map[string]string{"compose.yaml": "services:\n  web:\n    image: nginx\n  data-base: {}\n  $(reboot): {}\n"},
			[]string{"docker compose up -d", "docker compose stop", "docker compose restart data-base", "docker compose restart web"},
		},
		"nothing that can be read": {
			map[string]string{"package.json": `{"scripts":[]}`, "compose.yaml": "services: [", "Makefile/inside": "", "justfile": strings.Repeat("a:\n", longestFile)},
			nil,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			home := t.TempDir()
			write(t, filepath.Join(home, "shop", ".git"), map[string]string{"HEAD": ""})
			folder := write(t, filepath.Join(home, "shop"), one.files)
			found := below(t.Context(), home, all)
			if !found.Complete || len(one.lines) == 0 != (len(found.Projects) == 0) {
				t.Fatalf("the projects are %+v", found)
			}
			if len(one.lines) > 0 && (found.Projects[0].Folder != folder || !slices.Equal(linesOf(found.Projects[0]), one.lines)) {
				t.Fatalf("the project is %+v", found.Projects[0])
			}
		})
	}
}

func TestACommandTellsWhatItDoes(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	write(t, filepath.Join(home, "shop"), map[string]string{
		".git/HEAD":    "",
		"package.json": `{"scripts":{"clean":"rm  -rf\n\u202edist","long":"` + strings.Repeat("ä", longestDoes) + `"}}`,
		"Makefile":     "wipe:\n\t# all of it\n\t@rm -rf out\n\n\t-rm log\n",
	})
	want := []nodelink.ProjectTask{
		{Name: "clean", Line: "npm run clean", Does: "rm -rf dist"},
		{Name: "long", Line: "npm run long", Does: strings.Repeat("ä", longestDoes/2)},
		{Name: "wipe", Line: "make wipe", Does: "rm -rf out; rm log"},
	}
	if found := below(t.Context(), home, all); len(found.Projects) != 1 || !reflect.DeepEqual(found.Projects[0].Tasks, want) {
		t.Fatalf("the projects are %+v", found)
	}
}

func TestOnlyWhatCanRunIsNamed(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	write(t, home, map[string]string{
		"shop/.git/HEAD":    "",
		"shop/package.json": `{"scripts":{"test":"vitest"}}`,
		"shop/compose.yaml": "services: {web: {}}",
	})
	found := below(t.Context(), home, func(_ context.Context, program string) bool { return program == "npm" })
	if len(found.Projects) != 1 || !slices.Equal(linesOf(found.Projects[0]), []string{"npm run test"}) {
		t.Fatalf("the projects are %+v", found)
	}
}

func TestAWorktreeIsNoSecondProject(t *testing.T) {
	t.Parallel()
	home, script := t.TempDir(), `{"scripts":{"test":"vitest"}}`
	write(t, home, map[string]string{
		"shop/.git/HEAD":                     "",
		"shop/.git/worktrees/tree/commondir": "../..",
		"shop/package.json":                  script,
		"tree/.git":                          "gitdir: " + filepath.Join(home, "shop", ".git", "worktrees", "tree"),
		"tree/package.json":                  script,
	})
	if found := below(t.Context(), home, all); len(found.Projects) != 1 || found.Projects[0].Folder != filepath.Join(home, "shop") {
		t.Fatalf("the projects are %+v", found)
	}
}

func TestMoreThanFitsIsLeftOut(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	var file strings.Builder
	for index := range nodelink.MostProjectTasks - 1 {
		fmt.Fprintf(&file, "step-%d:\n", index)
	}
	for _, name := range []string{"one", "two", "three"} {
		write(t, filepath.Join(home, name), map[string]string{".git/HEAD": "", "Makefile": file.String()})
	}
	found := below(t.Context(), home, all)
	if found.Complete || len(found.Projects) != 2 || len(found.Projects[0].Tasks) != nodelink.MostProjectTasks-1 || len(found.Projects[1].Tasks) != 1 {
		t.Fatalf("%d projects are named, complete is %t", len(found.Projects), found.Complete)
	}
}
