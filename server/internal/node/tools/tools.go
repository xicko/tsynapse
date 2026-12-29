package tools

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const (
	askAgainAfter  = time.Hour
	askSoonerAfter = time.Minute
)

type finder struct {
	home         string
	system       string
	variable     func(name string) string
	loginFolders func(ctx context.Context) []string

	mutex     sync.Mutex
	asked     time.Time
	folders   []string
	fromLogin map[string]bool
	logger    *slog.Logger
	told      map[string]bool
}

var usual = sync.OnceValue(func() *finder {
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	return newFinder(home, runtime.GOOS, os.Getenv, askLoginShell)
})

func newFinder(home, system string, variable func(string) string, loginFolders func(context.Context) []string) *finder {
	return &finder{home: home, system: system, variable: variable, loginFolders: loginFolders, fromLogin: map[string]bool{}, told: map[string]bool{}}
}

func Find(ctx context.Context, name string) (string, error) {
	return usual().find(ctx, name)
}

func FindTyped(ctx context.Context, name string) (string, error) {
	return usual().locate(ctx, name)
}

func FindAll(ctx context.Context, names, more []string) []string {
	return usual().findAll(ctx, names, more)
}

func Folders() []string {
	return usual().known()
}

func (f *finder) find(ctx context.Context, name string) (string, error) {
	path, err := f.locate(ctx, name)
	if err != nil {
		f.tellMissing(name, nil)
	}
	return path, err
}

func (f *finder) locate(ctx context.Context, name string) (string, error) {
	if path, err := exec.LookPath(name); err == nil {
		return path, nil
	}
	if filepath.Base(name) != name {
		return "", fmt.Errorf("%s is not a program", name)
	}
	if path := in(f.fixed(), name); path != "" {
		return path, nil
	}
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if path := in(f.folders, name); path != "" {
		f.fromLogin[name] = true
		return path, nil
	}
	if !f.mayAsk(name) {
		return "", fmt.Errorf("%s was not found", name)
	}
	f.folders = f.loginFolders(ctx)
	f.asked = time.Now()
	if path := in(f.folders, name); path != "" {
		f.fromLogin[name] = true
		return path, nil
	}
	return "", fmt.Errorf("%s was not found", name)
}

func (f *finder) findAll(ctx context.Context, names, more []string) []string {
	var found []string
	known := map[string]bool{}
	for _, folder := range slices.Concat(absolute(os.Getenv("PATH")), f.known(), more) {
		for _, name := range names {
			path := in([]string{folder}, name)
			if path == "" {
				continue
			}
			target, err := filepath.EvalSymlinks(path)
			if err != nil || known[target] {
				continue
			}
			known[target] = true
			found = append(found, path)
		}
	}
	for _, name := range names {
		if len(found) > 0 {
			break
		}
		if path, err := f.locate(ctx, name); err == nil {
			found = append(found, path)
		}
	}
	if len(found) == 0 {
		for _, name := range names {
			f.tellMissing(name, more)
		}
	}
	return found
}

func (f *finder) mayAsk(name string) bool {
	patience := askAgainAfter
	if f.fromLogin[name] {
		patience = askSoonerAfter
	}
	return f.asked.IsZero() || clock.Since(f.asked) >= patience
}

func (f *finder) known() []string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	folders := f.fixed()
	for _, folder := range f.folders {
		if !slices.Contains(folders, folder) {
			folders = append(folders, folder)
		}
	}
	return folders
}

func (f *finder) fixed() []string {
	var folders []string
	for _, sdk := range []string{f.variable("ANDROID_HOME"), f.variable("ANDROID_SDK_ROOT")} {
		if filepath.IsAbs(sdk) {
			folders = append(folders, filepath.Join(sdk, "platform-tools"))
		}
	}
	if filepath.IsAbs(f.home) {
		for _, folder := range atHome(f.system) {
			folders = append(folders, filepath.Join(f.home, filepath.FromSlash(folder)))
		}
	}
	return append(folders, shared(f.system)...)
}

func atHome(system string) []string {
	folders := []string{".local/bin", "bin", ".bun/bin", ".volta/bin"}
	switch system {
	case "windows":
		return append(folders, "AppData/Local/Android/Sdk/platform-tools", "AppData/Local/Microsoft/WinGet/Links")
	case "darwin":
		return append(folders, ".local/share/mise/shims", ".asdf/shims", "Library/Android/sdk/platform-tools")
	default:
		return append(folders, ".local/share/mise/shims", ".asdf/shims", "Android/Sdk/platform-tools")
	}
}

func shared(system string) []string {
	usual := []string{"/usr/local/bin", "/usr/bin", "/bin", "/usr/sbin", "/sbin"}
	switch system {
	case "windows":
		return nil
	case "darwin":
		return append([]string{"/opt/homebrew/bin"}, usual...)
	default:
		return append(usual, "/home/linuxbrew/.linuxbrew/bin", "/snap/bin")
	}
}

func in(folders []string, name string) string {
	for _, folder := range folders {
		if path, err := exec.LookPath(filepath.Join(folder, name)); err == nil {
			return path
		}
	}
	return ""
}

func absolute(searchPath string) []string {
	return slices.DeleteFunc(filepath.SplitList(strings.TrimSpace(searchPath)), func(folder string) bool {
		return !filepath.IsAbs(folder)
	})
}
