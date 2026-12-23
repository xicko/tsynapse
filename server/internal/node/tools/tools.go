package tools

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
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
}

var usual = sync.OnceValue(func() *finder {
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	return newFinder(home, runtime.GOOS, os.Getenv, askLoginShell)
})

func newFinder(home, system string, variable func(string) string, loginFolders func(context.Context) []string) *finder {
	return &finder{home: home, system: system, variable: variable, loginFolders: loginFolders, fromLogin: map[string]bool{}}
}

func Find(ctx context.Context, name string) (string, error) {
	return usual().find(ctx, name)
}

func Folders() []string {
	return usual().known()
}

func (f *finder) find(ctx context.Context, name string) (string, error) {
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

func (f *finder) mayAsk(name string) bool {
	patience := askAgainAfter
	if f.fromLogin[name] {
		patience = askSoonerAfter
	}
	return f.asked.IsZero() || time.Since(f.asked) >= patience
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
