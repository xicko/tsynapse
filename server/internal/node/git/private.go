package git

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	FileLimit = 5 << 20

	excludesLimit = 1 << 20
	indexName     = "index"
	viewingName   = "viewing"
	emptyName     = "empty"
	noBranch      = "ref: refs/heads/none\n"

	clockGoesBack = time.Second
)

type private struct {
	program   Program
	directory string
	folder    string
	top       string
	index     string
}

func (p Program) inPrivate(directory, folder, top string) private {
	return private{program: p, directory: directory, folder: folder, top: top, index: indexName}
}

func (p private) viewing() private {
	p.index = viewingName
	return p
}

func (p private) fromTop() private {
	p.folder = p.top
	return p
}

func (p private) indexPath() string {
	return filepath.Join(p.directory, p.index)
}

func (p private) run(ctx context.Context, input []byte, arguments ...string) ([]byte, error) {
	return p.runWith(ctx, nil, input, arguments...)
}

func (p private) runWith(ctx context.Context, more []string, input []byte, arguments ...string) ([]byte, error) {
	before := p.indexTime()
	output, err := p.program.read(ctx, call{folder: p.folder, arguments: arguments, input: input, variables: p.variables(more...)})
	if written := p.indexTime(); !written.IsZero() && !written.Equal(before) {
		early := written.Add(-clockGoesBack)
		if undated := os.Chtimes(p.indexPath(), early, early); undated != nil && err == nil {
			return nil, fmt.Errorf("date an index: %w", undated)
		}
	}
	return output, err
}

func (p private) indexTime() time.Time {
	details, err := os.Lstat(p.indexPath())
	if err != nil {
		return time.Time{}
	}
	return details.ModTime()
}

func (p private) variables(more ...string) []string {
	return slices.Concat(p.place(), []string{"HOME=" + p.directory, "XDG_CONFIG_HOME=" + p.directory}, more)
}

func (p private) place() []string {
	nothing := filepath.Join(p.directory, emptyName)
	return []string{
		"GIT_DIR=" + p.directory,
		"GIT_WORK_TREE=" + p.top,
		"GIT_INDEX_FILE=" + p.indexPath(),
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_SYSTEM=" + nothing,
		"GIT_CONFIG_GLOBAL=" + nothing,
	}
}

func (p Program) prepare(place Place, directory string) (private, error) {
	for _, folder := range []string{"refs", "info", filepath.Join("objects", "info")} {
		if err := os.MkdirAll(filepath.Join(directory, folder), 0o700); err != nil {
			return private{}, fmt.Errorf("make a place for the state of a folder: %w", err)
		}
	}
	excludes, err := readAll(place.excludes)
	if err != nil {
		return private{}, err
	}
	for name, content := range map[string]string{
		"HEAD":                    noBranch,
		"config":                  place.configuration(),
		emptyName:                 "",
		"info/exclude":            excludes,
		"objects/info/alternates": quoted(place.objects) + "\n",
	} {
		if err := os.WriteFile(filepath.Join(directory, filepath.FromSlash(name)), []byte(content), 0o600); err != nil {
			return private{}, fmt.Errorf("prepare a place for the state of a folder: %w", err)
		}
	}
	return p.inPrivate(directory, place.Folder, place.Top), nil
}

func (p Place) configuration() string {
	version := 0
	if p.format != usualFormat {
		version = 1
	}
	lines := []string{
		"[core]",
		"repositoryformatversion = " + strconv.Itoa(version),
		"bare = false",
		"logAllRefUpdates = false",
		"safecrlf = false",
		"fsync = none",
		"looseCompression = 1",
		"bigFileThreshold = " + strconv.Itoa(FileLimit),
	}
	lines = append(lines, p.settings...)
	if p.format != usualFormat {
		lines = append(lines, "[extensions]", "objectformat = "+p.format)
	}
	return strings.Join(lines, "\n") + "\n"
}

func quoted(path string) string {
	path = filepath.ToSlash(path)
	if !strings.ContainsAny(path, "\"\\\n#") {
		return path
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`).Replace(path) + `"`
}

func readAll(paths []string) (string, error) {
	var all strings.Builder
	for _, path := range paths {
		content, err := readSome(path)
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("read what Git ignores: %w", err)
		}
		all.Write(content)
		all.WriteByte('\n')
	}
	return all.String(), nil
}

func readSome(path string) ([]byte, error) {
	folder, name := filepath.Split(path)
	file, err := os.DirFS(folder).Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	details, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !details.Mode().IsRegular() {
		return nil, fs.ErrNotExist
	}
	return io.ReadAll(io.LimitReader(file, excludesLimit))
}

func copyIndex(from, to string) error {
	folder, name := filepath.Split(from)
	source, err := os.DirFS(folder).Open(name)
	if errors.Is(err, fs.ErrNotExist) {
		return dropIndex(to)
	}
	if err != nil {
		return fmt.Errorf("open the index of a repository: %w", err)
	}
	defer func() { _ = source.Close() }()
	details, err := source.Stat()
	if err != nil {
		return fmt.Errorf("look at the index of a repository: %w", err)
	}
	home, err := os.OpenRoot(filepath.Dir(to))
	if err != nil {
		return fmt.Errorf("open the folder of an index: %w", err)
	}
	defer func() { _ = home.Close() }()
	target, err := home.OpenFile(filepath.Base(to), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("make an index: %w", err)
	}
	_, err = io.Copy(target, source)
	if err := errors.Join(err, target.Close()); err != nil {
		return fmt.Errorf("copy the index of a repository: %w", err)
	}
	if err := os.Chtimes(to, details.ModTime(), details.ModTime()); err != nil {
		return fmt.Errorf("date an index: %w", err)
	}
	return nil
}

func dropIndex(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove an index: %w", err)
	}
	return nil
}
