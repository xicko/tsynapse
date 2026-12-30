package trash

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/adrg/xdg"

	"github.com/xicko/tsynapse/server/internal/node/freename"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	filesFolder = "files"
	notesFolder = "info"
	noteEnding  = ".trashinfo"
	shared      = ".Trash"
	localTime   = "2006-01-02T15:04:05"

	longestName  = 200
	mostNumbered = 20
)

type can struct {
	folder string
	top    string
}

var errNoFolder = fmt.Errorf("%w that belongs to this account", ErrNone)

func Put(ctx context.Context, paths []string, check func(path string) error, tell func(path string, thrown Thrown, err error)) {
	each(ctx, paths, check, tell, func(path string) (Thrown, error) {
		return throw(path, filepath.Join(xdg.DataHome, "Trash"), time.Now())
	})
}

func throw(path, home string, now time.Time) (Thrown, error) {
	into, err := canFor(path, home)
	if err != nil {
		return Thrown{}, err
	}
	if path == into.folder || strings.HasPrefix(path, into.folder+"/") {
		return Thrown{}, ErrInTrash
	}
	if strings.HasPrefix(into.folder, path+"/") {
		return Thrown{}, ErrHolds
	}
	files, err := freename.Open(filepath.Join(into.folder, filesFolder))
	if err != nil {
		return Thrown{}, err
	}
	defer func() { _ = files.Close() }()
	notes, err := os.OpenRoot(filepath.Join(into.folder, notesFolder))
	if err != nil {
		return Thrown{}, err
	}
	defer func() { _ = notes.Close() }()
	written := path
	if into.top != "" {
		if written, err = filepath.Rel(into.top, path); err != nil {
			return Thrown{}, err
		}
	}
	note := fmt.Appendf(nil, "[Trash Info]\nPath=%s\nDeletionDate=%s\n", (&url.URL{Path: written}).EscapedPath(), now.Local().Format(localTime))
	for number := 1; number <= mostNames; number++ {
		name := numbered(filepath.Base(path), number)
		if err := writeNote(notes, name+noteEnding, note); errors.Is(err, fs.ErrExist) {
			continue
		} else if err != nil {
			return Thrown{}, err
		}
		err := put(path, files, name)
		if err == nil {
			return Thrown{From: path, Kept: filepath.Join(files.Path, name), Note: filepath.Join(into.folder, notesFolder, name+noteEnding)}, nil
		}
		if err = errors.Join(err, notes.Remove(name+noteEnding)); !errors.Is(err, fs.ErrExist) {
			return Thrown{}, err
		}
	}
	return Thrown{}, fs.ErrExist
}

func numbered(name string, number int) string {
	name = shorten.Bytes(name, longestName)
	switch {
	case number == 1:
		return name
	case number <= mostNumbered:
		return name + "." + strconv.Itoa(number)
	default:
		return name + "." + rand.Text()
	}
}

func canFor(path, home string) (can, error) {
	disk, err := diskOf(filepath.Dir(path))
	if err != nil {
		return can{}, err
	}
	if err := prepare(home); err != nil {
		return can{}, err
	}
	home, err = filepath.EvalSymlinks(home)
	if err != nil {
		return can{}, err
	}
	if at, err := diskOf(home); err == nil && at == disk {
		return can{folder: home}, nil
	}
	top := filepath.Dir(path)
	for above := filepath.Dir(top); above != top; above = filepath.Dir(above) {
		if at, err := diskOf(above); err != nil || at != disk {
			break
		}
		top = above
	}
	account := strconv.Itoa(os.Getuid())
	if entry, err := os.Lstat(filepath.Join(top, shared)); err == nil && entry.IsDir() && entry.Mode()&fs.ModeSticky != 0 {
		if folder := filepath.Join(top, shared, account); prepare(folder) == nil {
			return can{folder: folder, top: top}, nil
		}
	}
	folder := filepath.Join(top, shared+"-"+account)
	if err := prepare(folder); err != nil {
		return can{}, fmt.Errorf("%w: %w", ErrNone, err)
	}
	return can{folder: folder, top: top}, nil
}

func prepare(folder string) error {
	for _, inside := range []string{folder, filepath.Join(folder, filesFolder), filepath.Join(folder, notesFolder)} {
		if err := os.MkdirAll(inside, privateFolder); err != nil {
			return err
		}
		entry, err := os.Lstat(inside)
		if err != nil {
			return err
		}
		if told, isKnown := entry.Sys().(*syscall.Stat_t); !entry.IsDir() || !isKnown || int(told.Uid) != os.Getuid() {
			return errNoFolder
		}
	}
	return nil
}

func diskOf(folder string) (uint64, error) {
	entry, err := os.Stat(folder)
	if err != nil {
		return 0, err
	}
	told, isKnown := entry.Sys().(*syscall.Stat_t)
	if !isKnown {
		return 0, ErrNone
	}
	return told.Dev, nil
}
