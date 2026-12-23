package files

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/node"
)

const (
	partPrefix    = ".tsynapse-"
	partSuffix    = ".part"
	largestFile   = 64 << 30
	reservedBytes = 1 << 30
)

var (
	errNoFolder = errors.New("set TSYN_RECEIVE_DIR to the folder for received files")
	errAway     = errors.New("its folder for received files is not available")
	errNoRoom   = errors.New("it has no room for this file")
	errStorage  = errors.New("it could not write to its folder for received files")
	errDamaged  = errors.New("what arrived there does not match the hash of the file")
)

var refusals = []error{errNoRoom, errAway, errStorage, errDamaged}

func isRefused(err error) bool {
	return slices.ContainsFunc(refusals, func(refusal error) bool { return errors.Is(err, refusal) })
}

func describe(err error) string {
	for _, refusal := range refusals {
		if errors.Is(err, refusal) {
			return refusal.Error()
		}
	}
	return "it could not store the file"
}

type folder struct {
	path    string
	measure func(directory string) (diskspace.Space, error)

	mutex    sync.Mutex
	promised int64
}

func openFolder(configured string) (*folder, error) {
	if strings.TrimSpace(configured) == "" {
		return nil, errNoFolder
	}
	path, err := node.ConfiguredDirectory(configured)
	if err != nil {
		return nil, fmt.Errorf("TSYN_RECEIVE_DIR: %w", err)
	}
	opened := &folder{path: path, measure: diskspace.Measure}
	if err := opened.tidy(); err != nil {
		return nil, fmt.Errorf("TSYN_RECEIVE_DIR: %w", err)
	}
	trial, err := opened.create()
	if err != nil {
		return nil, fmt.Errorf("TSYN_RECEIVE_DIR: %w", err)
	}
	return opened, trial.drop()
}

func (f *folder) tidy() error {
	root, err := os.OpenRoot(f.path)
	if err != nil {
		return fmt.Errorf("open the folder: %w", err)
	}
	defer root.Close()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return fmt.Errorf("list the folder: %w", err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if !entry.Type().IsRegular() || !strings.HasPrefix(name, partPrefix) || !strings.HasSuffix(name, partSuffix) {
			continue
		}
		if err := root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("remove an unfinished file: %w", err)
		}
	}
	return nil
}

func (f *folder) hasRoomFor(size int64) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.checkRoom(size)
}

func (f *folder) checkRoom(size int64) error {
	measured, err := f.measure(f.path)
	if err != nil {
		return fmt.Errorf("%w: %w", errAway, err)
	}
	if size > largestFile || size > measured.Free-f.promised-reservedBytes {
		return errNoRoom
	}
	return nil
}

func (f *folder) promise(size int64) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if err := f.checkRoom(size); err != nil {
		return err
	}
	f.promised += size
	return nil
}

func (f *folder) settle(size int64) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.promised -= size
}
