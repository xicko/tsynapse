//go:build darwin || linux

package leftovers

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

const buildSize = 1 << 20

func (b *bench) build(names ...string) {
	b.t.Helper()
	for _, name := range names {
		b.write(name, strings.Repeat("a", buildSize))
	}
}

func (b *bench) builds() (Worktree, []Build) {
	b.t.Helper()
	worktree, isThere := b.look()["tree"]
	if !isThere {
		b.t.Fatal("the worktree is not found")
	}
	weight, err := weigh(b.t.Context(), Load{Folder: worktree.Path, Builds: worktree.Builds})
	if err != nil {
		b.t.Fatal(err)
	}
	return worktree, worktree.BuildsToClear(weight)
}

func foldersOf(builds []Build) []string {
	var folders []string
	for _, build := range builds {
		folders = append(folders, build.Folder)
	}
	return folders
}

func (b *bench) files() []string {
	b.t.Helper()
	var files []string
	err := filepath.WalkDir(b.at("work/tree"), func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			name, _ := filepath.Rel(b.at("work/tree"), path)
			files = append(files, name)
		}
		return err
	})
	if err != nil {
		b.t.Fatal(err)
	}
	return files
}

func later() time.Time { return time.Now().Add(builtLately + time.Minute) }

func TestOnlyBuildsGoAndEverythingElseStays(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("work/shop/.gitignore", "node_modules/\n/target\n.env\nout/\n")
	b.git("-C", b.at("work/shop"), "commit", "-q", "-a", "-m", "more to ignore")
	b.worktree("work/tree")
	b.build("work/tree/node_modules/a/b.js", "work/tree/node_modules/c.js", "work/tree/apps/web/node_modules/a.js", "work/tree/target/debug/shop", "work/tree/out/notes.txt")
	b.build("elsewhere/kept.js")
	b.write("work/tree/.env", "KEY=1")
	b.write("work/tree/new.txt", "new")
	b.write("work/tree/.gitignore", "node_modules/\n/target\n.env\nout/\n*.log\n")
	b.write("work/tree/build/ours.txt", "not ignored")
	if err := os.Symlink(b.at("elsewhere"), b.at("work/tree/node_modules/linked")); err != nil {
		t.Fatal(err)
	}
	worktree, builds := b.builds()
	if folders := foldersOf(builds); !slices.Equal(folders, []string{"node_modules", "target", "apps/web/node_modules"}) && !slices.Equal(folders, []string{"node_modules", "apps/web/node_modules", "target"}) {
		t.Fatalf("the builds are %q", folders)
	}
	bytes, err := ClearBuilds(t.Context(), b.program, worktree, []string{"node_modules", "target"}, later())
	if err != nil {
		t.Fatal(err)
	}
	if bytes < 3*buildSize || bytes > 4*buildSize {
		t.Errorf("%d bytes came free, not about %d", bytes, 3*buildSize)
	}
	if files := b.files(); !slices.Equal(files, []string{".env", ".git", ".gitignore", "apps/web/node_modules/a.js", "build/ours.txt", "new.txt", "out/notes.txt"}) {
		t.Errorf("what stays is %q", files)
	}
	if _, err := os.Stat(b.at("elsewhere/kept.js")); err != nil {
		t.Errorf("a file behind a link: %v", err)
	}
	if after := b.look()["tree"]; after.Files != worktree.Files || after.IgnoredCount != worktree.IgnoredCount || after.Commit != worktree.Commit {
		t.Errorf("Git sees %+v, before it saw %+v", after, worktree)
	}
}

func TestABuildThatHoldsMoreIsNotOffered(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(b *bench, folder string){
		"a file that Git knows": func(b *bench, folder string) { b.git("-C", folder, "add", "-f", "node_modules/a.js") },
		"a file of the last commit": func(b *bench, folder string) {
			b.git("-C", folder, "add", "-f", "node_modules/a.js")
			b.git("-C", folder, "commit", "-q", "-m", "a build")
			b.git("-C", folder, "rm", "-q", "--cached", "node_modules/a.js")
		},
		"a repository": func(b *bench, folder string) {
			b.git("init", "-q", filepath.Join(folder, "node_modules", "deep", "other"))
		},
		"a file nobody ignores": func(b *bench, _ string) { b.write("work/tree/.gitignore", ".env\n") },
		"a folder to read":      func(b *bench, _ string) { b.protect("work/tree/node_modules") },
		"a lock":                func(b *bench, folder string) { b.git("-C", folder, "worktree", "lock", folder) },
		"a link instead of it": func(b *bench, _ string) {
			b.remove("work/tree/node_modules")
			b.link("elsewhere", "work/tree/node_modules")
		},
		"no build":             func(b *bench, _ string) { b.remove("work/tree/node_modules") },
		"nothing worth asking": func(b *bench, _ string) { b.write("work/tree/node_modules/a.js", "small") },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			folder := b.worktree("work/tree")
			b.build("work/tree/node_modules/a.js", "elsewhere/kept.js")
			change(b, folder)
			before := b.files()
			worktree, builds := b.builds()
			if len(builds) != 0 {
				t.Errorf("offered are %+v", builds)
			}
			if _, err := ClearBuilds(t.Context(), b.program, worktree, []string{"node_modules"}, later()); !errors.Is(err, ErrBuildsChanged) {
				t.Errorf("the answer is %v", err)
			}
			if after := b.files(); !slices.Equal(after, before) {
				t.Errorf("of %q there is %q", before, after)
			}
		})
	}
}

func (b *bench) link(to, name string) {
	b.t.Helper()
	if err := os.Symlink(b.at(to), b.at(name)); err != nil {
		b.t.Fatal(err)
	}
}

func TestOnlyFoldersThatAreABuildCanBeNamed(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.worktree("work/tree")
	b.build("work/tree/node_modules/a.js", "work/outside/node_modules/a.js")
	worktree, _ := b.builds()
	for _, name := range []string{"", ".", "..", "../outside/node_modules", "node_modules/..", "./node_modules", "node_modules/a.js", "/", b.at("work/outside/node_modules"), ".git"} {
		if _, err := ClearBuilds(t.Context(), b.program, worktree, []string{"node_modules", name}, later()); !errors.Is(err, ErrBuildsChanged) {
			t.Errorf("%q gives %v", name, err)
		}
	}
	if files := b.files(); !slices.Equal(files, []string{".git", ".gitignore", "node_modules/a.js"}) {
		t.Fatalf("there is %q", files)
	}
}

func TestABuildOfAMomentAgoStays(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.worktree("work/tree")
	b.build("work/tree/node_modules/deep/a.js")
	worktree, builds := b.builds()
	if len(builds) != 1 {
		t.Fatalf("offered are %+v", builds)
	}
	if _, err := ClearBuilds(t.Context(), b.program, worktree, []string{"node_modules"}, time.Now()); !errors.Is(err, ErrBuiltLately) {
		t.Fatalf("the answer is %v", err)
	}
	if _, err := ClearBuilds(t.Context(), b.program, worktree, []string{"node_modules"}, later()); err != nil {
		t.Fatal(err)
	}
}

func TestABuildThatAProgramUsesStays(t *testing.T) {
	t.Parallel()
	for name, prepare := range map[string]func(b *bench, command *exec.Cmd){
		"it runs beside it": func(b *bench, command *exec.Cmd) { command.Dir = b.at("work/tree") },
		"it was told of a file": func(b *bench, command *exec.Cmd) {
			command.Args = append(command.Args, "-", b.at("work/tree/node_modules/a.js"))
		},
		"it has a file of it open": func(b *bench, command *exec.Cmd) {
			command.ExtraFiles = []*os.File{b.open("work/tree/node_modules/a.js")}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if runtime.GOOS != "linux" && name == "it has a file of it open" {
				t.Skip("this system does not say which files a program has open")
			}
			b := newBench(t)
			b.worktree("work/tree")
			b.build("work/tree/node_modules/a.js")
			command := exec.CommandContext(t.Context(), "cat")
			prepare(b, command)
			input, err := command.StdinPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := command.Start(); err != nil {
				t.Fatal(err)
			}
			worktree, _ := b.builds()
			_, err = ClearBuilds(t.Context(), b.program, worktree, []string{"node_modules"}, later())
			if inUse, isInUse := errors.AsType[*InUseError](err); !isInUse || inUse.Program != "cat" {
				t.Errorf("the answer is %v", err)
			}
			if err := errors.Join(input.Close(), command.Wait()); err != nil {
				t.Error(err)
			}
			if _, err = ClearBuilds(t.Context(), b.program, worktree, []string{"node_modules"}, later()); err != nil {
				t.Errorf("after the program the answer is %v", err)
			}
		})
	}
}

func TestWhatChangedAfterTheLookBringsAllBuildsBack(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(b *bench){
		"nothing":            func(*bench) {},
		"a new file":         func(b *bench) { b.write("work/tree/target/new.txt", "new") },
		"a file deep inside": func(b *bench) { b.write("work/tree/target/debug/shop", "other") },
		"a repository":       func(b *bench) { b.git("init", "-q", b.at("work/tree/target/debug/other")) },
		"a build that is gone": func(b *bench) {
			b.remove("work/tree/target")
		},
		"a link instead of it": func(b *bench) {
			b.remove("work/tree/target")
			b.link("elsewhere", "work/tree/target")
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.write("work/shop/.gitignore", "node_modules/\ntarget\n")
			b.git("-C", b.at("work/shop"), "commit", "-q", "-a", "-m", "more to ignore")
			b.worktree("work/tree")
			b.build("work/tree/node_modules/a.js", "work/tree/target/debug/shop", "elsewhere/kept.js")
			b.age("work/tree")
			worktree, _ := b.builds()
			seen, err := weigh(t.Context(), Load{Folder: worktree.Path, Builds: worktree.Builds})
			if err != nil {
				t.Fatal(err)
			}
			change(b)
			before := b.files()
			err = deleteFolders(t.Context(), worktree.Path, []string{"node_modules", "target"}, seen.Builds)
			if name == "nothing" {
				before = []string{".git", ".gitignore"}
			}
			if (err == nil) != (name == "nothing") {
				t.Errorf("the answer is %v", err)
			}
			if after := b.files(); !slices.Equal(after, before) {
				t.Errorf("there is %q, want %q", after, before)
			}
			if _, err := os.Stat(b.at("elsewhere/kept.js")); err != nil {
				t.Errorf("a file behind a link: %v", err)
			}
		})
	}
}

func (b *bench) age(name string) {
	b.t.Helper()
	before := time.Now().Add(-time.Hour)
	err := filepath.WalkDir(b.at(name), func(path string, _ fs.DirEntry, err error) error {
		return errors.Join(err, os.Chtimes(path, before, before))
	})
	if err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) open(name string) *os.File {
	b.t.Helper()
	file, err := os.OpenInRoot(b.base, name)
	if err != nil {
		b.t.Fatal(err)
	}
	b.t.Cleanup(func() { _ = file.Close() })
	return file
}

func TestWhatACrashLeavesOfABuildIsOfferedAgain(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.write("work/shop/.gitignore", "/apps/web/build\n")
	b.git("-C", b.at("work/shop"), "commit", "-q", "-a", "-m", "one build")
	b.worktree("work/tree")
	b.build("work/tree/apps/web/build/a.js")
	b.write("work/tree/apps/web/page.html", "ours")
	b.git("-C", b.at("work/tree"), "add", "-A")
	root, err := os.OpenRoot(b.at("work/tree"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	place, err := moveAside(root, "apps/web/build")
	if err != nil {
		t.Fatal(err)
	}
	worktree, builds := b.builds()
	if folders := foldersOf(builds); worktree.Files != 1 || worktree.IgnoredCount != 0 || !slices.Equal(folders, []string{place}) {
		t.Fatalf("after a crash there are %d files, %d ignored, and the builds %q", worktree.Files, worktree.IgnoredCount, folders)
	}
	if _, err := ClearBuilds(t.Context(), b.program, worktree, []string{place}, later()); err != nil {
		t.Fatal(err)
	}
	if files := b.files(); !slices.Equal(files, []string{".git", ".gitignore", "apps/web/page.html"}) {
		t.Fatalf("there is %q", files)
	}
}
