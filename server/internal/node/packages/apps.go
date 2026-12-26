package packages

import (
	"context"
	"errors"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	appFolder      = "/Applications"
	appEnding      = ".app"
	cameWithSystem = "Safari"
)

var (
	errApps        = errors.New("the folder for programs could not be read")
	errUnreadCasks = errors.New("some receipts of Homebrew could not be read, so its programs may be in this list")
)

type app struct {
	name string
	path string
}

type otherApps struct {
	folder   string
	homebrew []string
}

func (o otherApps) source() source {
	return source{manager: nodelink.ManagerNone, read: o.read}
}

func (o otherApps) read(ctx context.Context) ([]nodelink.Package, error) {
	apps, err := appsUnder(o.folder)
	if err != nil {
		return nil, err
	}
	fromCasks, problem := appsOfCasks(ctx, o.homebrew)
	found := []nodelink.Package{}
	for _, app := range apps {
		if app.name != cameWithSystem && !cameFromStore(app.path) && !slices.Contains(fromCasks, app.name) {
			found = append(found, nodelink.Package{Name: app.name})
		}
	}
	if ctx.Err() != nil {
		return found, ctx.Err()
	}
	if len(found) == 0 {
		return nil, errAbsent
	}
	if problem != nil {
		return found, errUnreadCasks
	}
	return found, nil
}

func appsUnder(folder string) ([]app, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, errApps
	}
	apps := appsAmong(folder, entries)
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasSuffix(entry.Name(), appEnding) {
			continue
		}
		inner := filepath.Join(folder, entry.Name())
		if within, err := os.ReadDir(inner); err == nil {
			apps = append(apps, appsAmong(inner, within)...)
		}
	}
	return apps, nil
}

func appsAmong(folder string, entries []os.DirEntry) []app {
	apps := []app{}
	for _, entry := range entries {
		name, isApp := strings.CutSuffix(entry.Name(), appEnding)
		if isApp && !strings.HasPrefix(name, ".") {
			apps = append(apps, app{name: name, path: filepath.Join(folder, entry.Name())})
		}
	}
	return apps
}

func appsOfCasks(ctx context.Context, folders []string) (names []string, problem error) {
	for _, folder := range folders {
		room := filepath.Join(folder, "Caskroom")
		casks, err := foldersIn(room)
		problem = errors.Join(problem, err)
		for _, cask := range casks {
			if ctx.Err() != nil {
				return names, ctx.Err()
			}
			read, err := readReceipt(room, filepath.Join(cask, ".metadata", receiptName))
			problem = errors.Join(problem, err)
			names = append(names, appsNamedIn(read.Artifacts)...)
		}
	}
	return names, problem
}

func appsNamedIn(artifact any) (names []string) {
	switch told := artifact.(type) {
	case string:
		if name, isApp := strings.CutSuffix(path.Base(told), appEnding); isApp {
			return []string{name}
		}
	case []any:
		for _, part := range told {
			names = append(names, appsNamedIn(part)...)
		}
	case map[string]any:
		for _, part := range told {
			names = append(names, appsNamedIn(part)...)
		}
	}
	return names
}
