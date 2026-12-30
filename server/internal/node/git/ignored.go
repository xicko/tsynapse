package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

const (
	ignoredNamed = 20

	CacheTag          = "CACHEDIR.TAG"
	CacheSignature    = "Signature: 8a477f597d28d172789f06886806bc55"
	pythonEnvironment = "pyvenv.cfg"
	repositoryFolder  = ".git"
)

var foldersOfTools = []string{
	"node_modules", "bower_components", "jspm_packages", "web_modules", ".pnpm-store", ".npm", ".yarn", ".husky/_",
	".next", ".nuxt", ".output", ".nitro", ".svelte-kit", ".astro", ".docusaurus", ".angular", ".vite", ".parcel-cache", ".turbo", ".nx", ".expo", ".metro",
	"__pycache__", "__pypackages__", "venv", ".venv", "site-packages", ".eggs", ".tox", ".nox", ".mypy_cache", ".pytest_cache", ".ruff_cache", ".ipynb_checkpoints", ".pixi",
	"build", "dist", "target", "obj", "_build", ".build", "dist-newstyle", ".stack-work", "cmake-build-debug", "cmake-build-release", "zig-cache", ".zig-cache", "zig-out",
	".gradle", ".kotlin", ".cxx", ".externalnativebuild", "pods", "carthage", "deriveddata", ".swiftpm", ".dart_tool", ".godot",
	"coverage", "htmlcov", ".nyc_output", ".cache", ".sass-cache", "vendor", ".terraform",
}

var filesOfTools = []string{
	".ds_store", "thumbs.db", "desktop.ini", "*.pyc", "*.pyo", "*.class", "*.o", "*.tsbuildinfo", ".eslintcache", ".stylelintcache",
	"next-env.d.ts", "expo-env.d.ts", ".yarn-integrity", ".flutter-plugins", ".flutter-plugins-dependencies",
}

type ignoredFiles struct {
	top    string
	names  []string
	count  int64
	builds []string
}

func isFolderOfTool(name string) bool {
	below := "/" + strings.ToLower(name)
	return slices.ContainsFunc(foldersOfTools, func(folder string) bool { return strings.HasSuffix(below, "/"+folder) })
}

func isFileOfTool(name string) bool {
	name = strings.ToLower(path.Base(name))
	return slices.ContainsFunc(filesOfTools, func(pattern string) bool {
		fits, _ := path.Match(pattern, name)
		return fits
	})
}

func (p private) ignored(ctx context.Context) (ignoredFiles, error) {
	found := ignoredFiles{top: p.top}
	output, err := p.run(ctx, nil, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory")
	if err != nil {
		return found, fmt.Errorf("look for ignored files: %w", err)
	}
	var folders []string
	for _, entry := range records(output) {
		if last := len(folders) - 1; last >= 0 && strings.HasPrefix(entry, folders[last]) {
			continue
		}
		if strings.HasSuffix(entry, "/") {
			folders = append(folders, entry)
		} else {
			found.add(entry)
		}
	}
	for len(folders) > 0 {
		if ctx.Err() != nil {
			return found, ctx.Err()
		}
		folders = append(folders[1:], found.open(strings.TrimSuffix(folders[0], "/"))...)
	}
	return found, nil
}

func (f *ignoredFiles) add(name string) {
	if isFileOfTool(name) || isFolderOfTool(name) && f.isLink(name) {
		return
	}
	f.note(name)
}

func (f *ignoredFiles) note(name string) {
	f.count++
	if len(f.names) < ignoredNamed {
		f.names = append(f.names, name)
	}
}

func (f *ignoredFiles) open(folder string) (inside []string) {
	if isFolderOfTool(folder) {
		f.builds = append(f.builds, folder)
		return nil
	}
	entries, err := os.ReadDir(f.place(folder))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		f.note(folder)
		return nil
	}
	if slices.ContainsFunc(entries, func(entry fs.DirEntry) bool { return f.isMarked(folder, entry.Name()) }) {
		f.builds = append(f.builds, folder)
		return nil
	}
	for _, entry := range entries {
		name := folder + "/" + entry.Name()
		switch {
		case !entry.IsDir():
			f.add(name)
		case entry.Name() == repositoryFolder:
			f.note(name)
		default:
			inside = append(inside, name)
		}
	}
	return inside
}

func (f *ignoredFiles) isMarked(folder, name string) bool {
	if name == pythonEnvironment {
		return true
	}
	if name != CacheTag {
		return false
	}
	tag, err := os.Open(f.place(folder + "/" + name))
	if err != nil {
		return false
	}
	defer func() { _ = tag.Close() }()
	signature := make([]byte, len(CacheSignature))
	_, err = io.ReadFull(tag, signature)
	return err == nil && bytes.Equal(signature, []byte(CacheSignature))
}

func (f *ignoredFiles) isLink(name string) bool {
	details, err := os.Lstat(f.place(name))
	return err == nil && details.Mode()&fs.ModeSymlink != 0
}

func (f *ignoredFiles) place(name string) string {
	return filepath.Join(f.top, filepath.FromSlash(name))
}

func (p private) unknownTo(ctx context.Context, commit string, folders []string) ([]string, error) {
	if len(folders) == 0 {
		return nil, nil
	}
	known, err := p.run(ctx, nil, slices.Concat([]string{"ls-tree", "-z", "--name-only", commit, "--"}, folders)...)
	if err != nil {
		return nil, fmt.Errorf("look for folders of a commit: %w", err)
	}
	inCommit := records(known)
	return slices.DeleteFunc(folders, func(folder string) bool { return slices.Contains(inCommit, folder) }), nil
}

func (p Program) IsFileOfRepository(ctx context.Context, path string) (bool, error) {
	_, err := p.read(ctx, call{folder: filepath.Dir(path), variables: []string{"GIT_LITERAL_PATHSPECS=0"}, arguments: []string{"check-ignore", "-q", "--", filepath.Base(path)}})
	var failed *failure
	switch {
	case err == nil:
		return false, nil
	case errors.As(err, &failed) && failed.code == 1:
		return true, nil
	case errors.As(err, &failed) && failed.says("not a git repository"):
		return false, nil
	default:
		return false, fmt.Errorf("ask whether Git ignores a file: %w", err)
	}
}
