package filelist

import (
	"bufio"
	"bytes"
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

const (
	mostPaths = 200_000
	mostLooks = 400_000
	mostDepth = 24
	marker    = ".git"

	separator   = "\x00"
	appleShim   = "/usr/bin/git"
	appleSelect = "/usr/bin/xcode-select"
)

var skipped = []string{marker, "node_modules", ".Trash", "Library"}

type Found struct {
	Paths    []string
	Complete bool
}

type search struct {
	git   string
	found Found
	looks int
}

func Of(ctx context.Context, directory string) Found {
	looking := &search{git: findGit(ctx), found: Found{Complete: true}}
	if isInRepository(directory) && looking.listWithGit(ctx, directory, "") && (len(looking.found.Paths) > 0 || isRepository(directory)) {
		return looking.found
	}
	looking.walk(ctx, directory)
	return looking.found
}

func isInRepository(directory string) bool {
	for folder := directory; ; folder = filepath.Dir(folder) {
		if isRepository(folder) {
			return true
		}
		if folder == filepath.Dir(folder) {
			return false
		}
	}
}

func isRepository(folder string) bool {
	_, err := os.Lstat(filepath.Join(folder, marker))
	return err == nil
}

func (s *search) add(file string) bool {
	if last := len(s.found.Paths) - 1; last >= 0 && s.found.Paths[last] == file {
		return true
	}
	if len(s.found.Paths) >= mostPaths {
		s.found.Complete = false
		return false
	}
	s.found.Paths = append(s.found.Paths, file)
	return true
}

func newCommand(ctx context.Context, program string, arguments ...string) *exec.Cmd {
	command := exec.CommandContext(ctx, program)
	command.Args = append(command.Args, arguments...)
	return command
}

func (s *search) listWithGit(ctx context.Context, directory, prefix string) bool {
	if s.git == "" {
		return false
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	command := newCommand(ctx, s.git,
		"-c", "core.fsmonitor=false", "-c", "core.hooksPath="+os.DevNull, "-c", "core.quotePath=false",
		"ls-files", "-z", "--cached", "--others", "--exclude-standard")
	command.Dir = directory
	command.Env = append(plainEnvironment(), "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	command.WaitDelay = time.Second
	output, err := command.StdoutPipe()
	if err != nil || command.Start() != nil {
		return false
	}
	before := len(s.found.Paths)
	lines := bufio.NewScanner(output)
	lines.Split(betweenZeros)
	isFull := false
	for lines.Scan() {
		if file := lines.Text(); file != "" && !strings.HasSuffix(file, "/") && !s.add(path.Join(prefix, file)) {
			isFull = true
			break
		}
	}
	if isFull {
		cancel()
		_ = command.Wait()
		return true
	}
	if command.Wait() != nil {
		s.found.Paths = s.found.Paths[:before]
		return false
	}
	return true
}

func plainEnvironment() []string {
	return slices.DeleteFunc(os.Environ(), func(entry string) bool { return strings.HasPrefix(strings.ToUpper(entry), "GIT_") })
}

func betweenZeros(data []byte, atEnd bool) (advance int, token []byte, err error) {
	if place := bytes.Index(data, []byte(separator)); place >= 0 {
		return place + 1, data[:place], nil
	}
	if atEnd {
		return len(data), nil, nil
	}
	return 0, nil, nil
}

func (s *search) walk(ctx context.Context, directory string) {
	folder, err := os.OpenRoot(directory)
	if err != nil {
		s.found.Complete = false
		return
	}
	defer func() { _ = folder.Close() }()
	_ = fs.WalkDir(folder.FS(), ".", func(place string, entry fs.DirEntry, err error) error {
		s.looks++
		if ctx.Err() != nil || s.looks > mostLooks {
			s.found.Complete = false
			return fs.SkipAll
		}
		if err != nil {
			s.found.Complete = false
			if entry != nil && entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !entry.IsDir() {
			if (entry.Type().IsRegular() || entry.Type()&fs.ModeSymlink != 0) && !s.add(place) {
				return fs.SkipAll
			}
			return nil
		}
		return s.enter(ctx, directory, place, entry.Name())
	})
}

func (s *search) enter(ctx context.Context, directory, place, name string) error {
	if place == "." {
		return nil
	}
	if slices.Contains(skipped, name) || strings.Count(place, "/") >= mostDepth {
		return fs.SkipDir
	}
	inside := filepath.Join(directory, filepath.FromSlash(place))
	if isRepository(inside) && s.listWithGit(ctx, inside, place) {
		return fs.SkipDir
	}
	return nil
}

func findGit(ctx context.Context) string {
	program, err := exec.LookPath("git")
	if err != nil || !filepath.IsAbs(program) {
		return ""
	}
	if runtime.GOOS == "darwin" && program == appleShim && exec.CommandContext(ctx, appleSelect, "--print-path").Run() != nil {
		return ""
	}
	return program
}
