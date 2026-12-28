package folders

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	atHome       = "~"
	marker       = ".stfolder"
	ignoreFile   = ".stignore"
	repository   = ".git"
	hubSettings  = "hub.env"
	mostCounted  = 100_000
	countingTime = 8 * time.Second
	longestPath  = 500
)

const (
	holdsPrograms    = "programs start from the folder %s in it, so it is never synced"
	endsWindowsDrops = ". "
)

type refusal string

func (r refusal) Error() string {
	return string(r)
}

const (
	errOutside    = refusal("the folder has to be inside of the home folder of this computer")
	errHome       = refusal("the home folder itself cannot be synced, choose a folder in it")
	errHidden     = refusal("hidden folders hold keys and settings, so they are never synced")
	errSystem     = refusal("programs keep their settings there, so it is never synced")
	errStarts     = refusal("programs start from there, so it is never synced")
	errCloud      = refusal("another service already syncs this folder")
	errAsks       = refusal("macOS asks on its screen before a program may read this folder. Choose one beside it, for example in Synced")
	errRepository = refusal("there is a Git repository in this folder. Git takes care of those, and Syncthing would damage them")
	errSyncthing  = refusal("another Syncthing already syncs this folder")
	errOverlaps   = refusal("this folder lies in another synced folder, or holds one")
	errHub        = refusal("the hub of tsynapse keeps its passwords and backups there, so it never leaves this computer")
	errNoFolder   = refusal("there is a file with this name, not a folder")
	errTooSlow    = refusal("this folder answers too slowly")
	errHoldsFiles = refusal("there are files in this folder that were not there when it was chosen. Add this computer again, then they go to the others, too")
	errNoLines    = refusal("the file .stignore in this folder cannot be read. It has to be an ordinary file, not a link to another place")
	errNotStarted = refusal("Syncthing did not start")
	errEnded      = refusal("Syncthing ended by itself")
	errStillRuns  = refusal("Syncthing from the last start does not end")
	errGone       = refusal("the folder is gone from this computer. Nothing was deleted elsewhere. Add this computer again, then it gets the files of the others")
)

var (
	settingsFolders = []string{"library", "appdata", "application data", "local settings", "snap"}
	programFolders  = []string{"applications", "start menu", "scoop"}
	pathFolders     = []string{"bin", "shims"}
	startFolders    = []string{"bin", "shims", "node_modules", "powershell", "windowspowershell"}
	cloudFolders    = []string{"onedrive", "dropbox", "google drive", "googledrive", "icloud", "nextcloud", "owncloud", "pcloud", "proton drive", "megasync", "box sync"}
	askedFolders    = []string{"desktop", "documents", "downloads", "movies", "music", "pictures"}
)

type rules struct {
	home   string
	system string
}

type spot struct {
	shown string
	full  string
}

func (r rules) find(name, path string) (spot, error) {
	if path == "" {
		path = nodelink.UsualFolderPath(name)
	}
	if len(path) > longestPath || strings.ContainsFunc(path, func(letter rune) bool { return letter < ' ' }) {
		return spot{}, errOutside
	}
	home, err := filepath.EvalSymlinks(r.home)
	if err != nil {
		return spot{}, err
	}
	full := r.absolute(path)
	below, err := relative(r.home, full)
	if err != nil {
		if below, err = relative(home, full); err != nil {
			return spot{}, err
		}
	}
	real, err := resolved(filepath.Join(home, below))
	if err != nil {
		return spot{}, err
	}
	belowReally, err := relative(home, real)
	if err != nil {
		return spot{}, err
	}
	for _, one := range []string{below, belowReally} {
		if err := r.allows(one); err != nil {
			return spot{}, err
		}
	}
	switch {
	case isBelowOneWith(repository, home, real):
		return spot{}, errRepository
	case isBelowOneWith(hubSettings, home, real):
		return spot{}, errHub
	}
	return spot{shown: atHome + "/" + filepath.ToSlash(below), full: real}, nil
}

func isBelowOneWith(name, home, full string) bool {
	for at := full; at != home && at != filepath.Dir(at); at = filepath.Dir(at) {
		if _, err := os.Lstat(filepath.Join(at, name)); err == nil {
			return true
		}
	}
	return false
}

func (r rules) absolute(path string) string {
	rest, isAtHome := strings.CutPrefix(path, atHome)
	if isAtHome && (rest == "" || os.IsPathSeparator(rest[0]) || rest[0] == '\\' && r.system == "windows") {
		return filepath.Join(r.home, filepath.FromSlash(rest))
	}
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(r.home, filepath.FromSlash(path))
}

func relative(home, full string) (string, error) {
	below, err := filepath.Rel(home, full)
	switch {
	case err != nil, !filepath.IsLocal(below):
		return "", errOutside
	case below == ".":
		return "", errHome
	default:
		return below, nil
	}
}

func resolved(full string) (string, error) {
	rest := ""
	for at := full; ; {
		real, err := filepath.EvalSymlinks(at)
		if err == nil {
			return filepath.Join(real, rest), nil
		}
		if errors.Is(err, fs.ErrPermission) {
			return "", err
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", errNoFolder
		}
		if _, err := os.Lstat(at); err == nil {
			return "", errOutside
		}
		parent := filepath.Dir(at)
		if parent == at {
			return "", errOutside
		}
		at, rest = parent, filepath.Join(filepath.Base(at), rest)
	}
}

func (r rules) allows(below string) error {
	parts := strings.Split(strings.ToLower(filepath.ToSlash(below)), "/")
	if slices.ContainsFunc(parts, func(part string) bool { return strings.HasPrefix(part, ".") }) {
		return errHidden
	}
	for i, part := range parts {
		parts[i] = strings.TrimRight(part, endsWindowsDrops)
	}
	first := parts[0]
	switch {
	case slices.Contains(settingsFolders, first):
		return errSystem
	case slices.Contains(programFolders, first), slices.ContainsFunc(parts, func(part string) bool { return slices.Contains(startFolders, part) }):
		return errStarts
	case slices.ContainsFunc(cloudFolders, func(name string) bool { return strings.HasPrefix(first, name) }):
		return errCloud
	case r.system == "darwin" && slices.Contains(askedFolders, first):
		return errAsks
	}
	return nil
}

func survey(ctx context.Context, at spot, ownMark string) (nodelink.FolderPlace, error) {
	place := nodelink.FolderPlace{Path: at.shown}
	entry, err := os.Lstat(at.full)
	if errors.Is(err, fs.ErrNotExist) {
		return place, nil
	}
	if err != nil {
		return place, err
	}
	if !entry.IsDir() {
		return place, errNoFolder
	}
	ctx, cancel := context.WithTimeout(ctx, countingTime)
	defer cancel()
	counted := 0
	err = filepath.WalkDir(at.full, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		counted++
		switch {
		case ctx.Err() != nil:
			return errTooSlow
		case counted > mostCounted:
			place.More = true
			return fs.SkipAll
		case entry.Name() == repository:
			return errRepository
		case entry.Name() == hubSettings:
			return errHub
		case path == ownMark && entry.IsDir():
			return fs.SkipDir
		case entry.Name() == marker:
			return errSyncthing
		case ownMark == "" && entry.IsDir() && filepath.Dir(path) == at.full && slices.Contains(pathFolders, strings.ToLower(entry.Name())):
			return refusal(fmt.Sprintf(holdsPrograms, entry.Name()))
		case entry.IsDir() || entry.Name() == ignoreFile:
			return nil
		}
		place.Files++
		if information, err := entry.Info(); err == nil && information.Mode().IsRegular() {
			place.Bytes += information.Size()
		}
		return nil
	})
	return place, err
}

func overlap(one, other string) bool {
	return one == other || within(one, other) || within(other, one)
}

func within(outer, inner string) bool {
	below, err := filepath.Rel(outer, inner)
	return err == nil && filepath.IsLocal(below)
}
