package packages

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func newSetUp(folder string) setUp {
	return setUp{
		settings: folder,
		brew:     func() string { return "/opt/homebrew/bin/brew" },
		apt:      func() string { return "/usr/bin/apt-get" },
		winget:   func(context.Context) (string, error) { return "winget.exe", nil },
	}
}

func (s setUp) ask(t *testing.T, lists ...nodelink.PackageList) (string, error) {
	t.Helper()
	body, err := json.Marshal(nodelink.PackageLists{Lists: lists})
	if err != nil {
		t.Fatal(err)
	}
	answer, err := s.handle(t.Context(), body, nil)
	if err != nil {
		return "", err
	}
	written, isCommand := answer.(nodelink.PackageCommand)
	if !isCommand {
		t.Fatalf("the answer is %T", answer)
	}
	return written.Command, nil
}

func wantFile(t *testing.T, want string, path ...string) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(path...))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("the file has\n%s\nwant\n%s", got, want)
	}
}

func listOf(manager nodelink.PackageManager, packages ...nodelink.Package) nodelink.PackageList {
	return nodelink.PackageList{Manager: manager, Packages: packages}
}

func TestABrewfileHasOnlyLinesThatWeWrote(t *testing.T) {
	t.Parallel()
	folder := filepath.Join(t.TempDir(), "Application Support")
	command, err := newSetUp(folder).ask(t,
		listOf(nodelink.ManagerHomebrew,
			nodelink.Package{Name: "postgresql@18", Kind: nodelink.PackageFormula},
			nodelink.Package{Name: "acme/tools/plan", Kind: nodelink.PackageFormula},
			nodelink.Package{Name: "firefox", Kind: nodelink.PackageCask}),
		listOf(nodelink.ManagerAppStore,
			nodelink.Package{Name: "Plan & Draw", Number: "497799835"},
			nodelink.Package{Name: `#{system("id")}", id: 1; system("id`, Number: "12"},
			nodelink.Package{Name: "★", Number: "13"}))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(folder, setUpFolder, "Brewfile")
	if want := "/opt/homebrew/bin/brew bundle install --no-upgrade --file='" + path + "'"; command != want {
		t.Errorf("the command is %s, want %s", command, want)
	}
	wantFile(t, `brew "postgresql@18"
brew "acme/tools/plan", trusted: true
cask "firefox"
mas "Plan Draw", id: 497799835
mas "system id id 1 system id", id: 12
mas "App", id: 13
`, path)
}

func TestALinuxComputerGetsBothManagersInOneLine(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	command, err := newSetUp(folder).ask(t,
		listOf(nodelink.ManagerHomebrew, nodelink.Package{Name: "gh", Kind: nodelink.PackageFormula}),
		listOf(nodelink.ManagerAPT, nodelink.Package{Name: "g++"}, nodelink.Package{Name: "ripgrep"}))
	if err != nil {
		t.Fatal(err)
	}
	place := filepath.Join(folder, setUpFolder)
	want := "sudo apt-get update && sudo xargs -o -a " + quoteForUnix(filepath.Join(place, "apt.txt")) + " -n 1 apt-get install -y; " +
		"/opt/homebrew/bin/brew bundle install --no-upgrade --file=" + quoteForUnix(filepath.Join(place, "Brewfile"))
	if command != want {
		t.Errorf("the command is %s, want %s", command, want)
	}
	wantFile(t, "g++\nripgrep\n", place, "apt.txt")
}

func TestTheFileForWingetCanBeReadBack(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	programs := []nodelink.Package{{Name: "Git.Git"}, {Name: "Mozilla.Firefox"}, {Name: "9NBLGGH4NNS1", Kind: nodelink.PackageStore}}
	command, err := newSetUp(folder).ask(t, listOf(nodelink.ManagerWinget, programs...))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(folder, setUpFolder, "winget.json")
	if want := `winget import --ignore-unavailable --no-upgrade -i "` + path + `"`; command != want {
		t.Errorf("the command is %s, want %s", command, want)
	}
	written, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	read, err := parseWinget(written)
	if err != nil || shown(listOf(nodelink.ManagerWinget, read...)) != "Git.Git, Mozilla.Firefox, store 9NBLGGH4NNS1" {
		t.Errorf("%v was read back, %v", read, err)
	}
}

func TestNothingIsWrittenForAListThatIsNotRight(t *testing.T) {
	t.Parallel()
	without := newSetUp("")
	without.brew = func() string { return "" }
	without.apt = func() string { return "" }
	without.winget = func(context.Context) (string, error) { return "", exec.ErrNotFound }
	homebrew := listOf(nodelink.ManagerHomebrew, nodelink.Package{Name: "gh", Kind: nodelink.PackageFormula})
	cases := map[string]struct {
		setUp func(folder string) setUp
		list  nodelink.PackageList
		code  nodelink.Code
	}{
		"a line of Ruby":            {newSetUp, listOf(nodelink.ManagerHomebrew, nodelink.Package{Name: "gh\"\nsystem \"id", Kind: nodelink.PackageFormula}), nodelink.CodeInvalid},
		"an option":                 {newSetUp, listOf(nodelink.ManagerAPT, nodelink.Package{Name: "--force-yes"}), nodelink.CodeInvalid},
		"an unknown manager":        {newSetUp, listOf("pip", nodelink.Package{Name: "requests"}), nodelink.CodeInvalid},
		"an app without its number": {newSetUp, listOf(nodelink.ManagerAppStore, nodelink.Package{Name: "Draw"}), nodelink.CodeInvalid},
		"no program":                {newSetUp, listOf(nodelink.ManagerHomebrew), nodelink.CodeInvalid},
		"no Homebrew":               {func(string) setUp { return without }, homebrew, nodelink.CodeNotFound},
		"no apt":                    {func(string) setUp { return without }, listOf(nodelink.ManagerAPT, nodelink.Package{Name: "ripgrep"}), nodelink.CodeNotFound},
		"no winget":                 {func(string) setUp { return without }, listOf(nodelink.ManagerWinget, nodelink.Package{Name: "Git.Git"}), nodelink.CodeNotFound},
		"no settings folder":        {func(string) setUp { return newSetUp("") }, homebrew, nodelink.CodeUnavailable},
		"a folder with a variable":  {func(folder string) setUp { return newSetUp(filepath.Join(folder, "$HOME")) }, listOf(nodelink.ManagerWinget, nodelink.Package{Name: "Git.Git"}), nodelink.CodeUnavailable},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if command, err := test.setUp(t.TempDir()).ask(t, test.list); !nodelink.HasCode(err, test.code) {
				t.Errorf("the answer is %q, %v", command, err)
			}
		})
	}
}

func TestAShellReadsAQuotedPathAsItIs(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("there is no sh on Windows")
	}
	for _, path := range []string{"/home/ada/.config/tsynapse", "/Users/ada/Library/Application Support/x", `/tmp/it's $HOME "and" \n; id`} {
		read, err := exec.CommandContext(t.Context(), "sh", "-c", "printf %s "+quoteForUnix(path)).Output()
		if err != nil && !errors.Is(err, exec.ErrNotFound) {
			t.Fatal(err)
		}
		if strings.TrimSpace(string(read)) != path {
			t.Errorf("%s was read as %s", path, read)
		}
	}
}
