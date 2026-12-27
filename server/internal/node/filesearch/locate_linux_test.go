package filesearch

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func standIn(t *testing.T, script string) (system list, asked func() []string) {
	t.Helper()
	folder := t.TempDir()
	program := filepath.Join(folder, "locate")
	if err := os.WriteFile(program, []byte("#!/bin/sh\nprintf '%s\\0' \"$LC_ALL\" \"$@\" >\"$0.asked\"\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	return locate(program), func() []string {
		written, err := os.ReadFile(program + ".asked")
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSuffix(string(written), "\x00"), "\x00")
	}
}

func TestTheListOfLinuxIsAsked(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	place(t, home, "a b/the plan\nof May.txt", "plan.txt", "node_modules/plan.txt")
	system, asked := standIn(t, `printf '%s\0' "`+home+`/a b/the plan
of May.txt" "`+home+`/gone/plan.txt" "`+home+`/node_modules/plan.txt" "`+home+`/plan.txt" "`+home+`/plan.txt"`)
	found, names := lookFor(t, home, "plan", system)
	if !slices.Equal(names, []string{"plan.txt", "a b/the plan\nof May.txt"}) || found.Source != nodelink.SourceLocate || !found.Complete {
		t.Fatalf("found %q by %s, complete %v", names, found.Source, found.Complete)
	}
	lookFor(t, home, "--help $(id) `id` a*b", system)
	if want := []string{"C.UTF-8", "-A", "-i", "-b", "-0", "--", "--help", "$(id)", "`id`", `*a\*b*`}; !slices.Equal(asked(), want) {
		t.Fatalf("locate was asked %q, want %q", asked(), want)
	}
}

func TestWhatTheListDoesNotKnowIsLookedUp(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	place(t, home, "made today.txt")
	for script, source := range map[string]nodelink.FileSource{
		"exit 1":                         nodelink.SourceLocate,
		"echo 'no database' >&2; exit 1": nodelink.SourceWalk,
	} {
		system, _ := standIn(t, script)
		if found, names := lookFor(t, home, "today", system); !slices.Equal(names, []string{"made today.txt"}) || found.Source != nodelink.SourceWalk || !found.Complete {
			t.Errorf("%s found %q by %s", script, names, found.Source)
		}
		if found, names := lookFor(t, home, "yesterday", system); len(names) != 0 || found.Source != source || !found.Complete {
			t.Errorf("%s found %q by %s, complete %v, want nothing by %s", script, names, found.Source, found.Complete, source)
		}
	}
}

func TestWhatASlowListSaidInTimeIsKept(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	place(t, home, "plan.txt")
	said := filepath.Join(home, "said")
	system, _ := standIn(t, `printf '%s\0' "`+home+`/plan.txt"; touch "`+said+`"; exec sleep 60`)
	wanted, err := wishFor("plan")
	if err != nil {
		t.Fatal(err)
	}
	caught := newCatch(wanted, home, nil)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	ended := make(chan error, 1)
	go func() { ended <- system.ask(ctx, caught) }()
	until.True(t, "the list said something", func() bool {
		_, err := os.Stat(said)
		return err == nil
	})
	cancel()
	if err := until.Received(t, ended); !errors.Is(err, context.Canceled) {
		t.Fatalf("a list that was stopped = %v", err)
	}
	if files, _ := caught.files(t.Context()); len(files) != 1 || files[0].Name != "plan.txt" {
		t.Fatalf("what it said before is %+v", files)
	}
}

func TestARealListFindsWhatIsTyped(t *testing.T) {
	t.Parallel()
	program, err := exec.LookPath("plocate")
	if err != nil {
		t.Skip("this computer has no plocate")
	}
	updater, err := exec.LookPath("updatedb.plocate")
	if err != nil {
		t.Skip("this computer cannot make a list")
	}
	home := t.TempDir()
	place(t, home, "a*b.txt", "axb.txt", "-lead.txt", "[x]_y.txt", "x_y.txt", `back\slash.txt`, "ÜBER uns.txt", "it's.txt")
	database := filepath.Join(t.TempDir(), "list.db")
	if output, err := exec.CommandContext(t.Context(), updater, "-U", home, "-o", database, "--require-visibility", "no").CombinedOutput(); err != nil {
		t.Fatalf("make a list: %v, %s", err, output)
	}
	system := locate(program)
	ask := system.begin
	system.begin = func(command *exec.Cmd, words []string) {
		ask(command, words)
		command.Args = slices.Insert(command.Args, 1, "-d", database)
	}
	for query, want := range map[string]string{
		"a*b": "a*b.txt", "-lead": "-lead.txt", "[x]": "[x]_y.txt", `k\s`: `back\slash.txt`, "uns über": "ÜBER uns.txt", "it's": "it's.txt",
	} {
		if found, names := lookFor(t, home, query, system); !slices.Equal(names, []string{want}) || found.Source != nodelink.SourceLocate {
			t.Errorf("%q found %q by %s, want %q", query, names, found.Source, want)
		}
	}
}
