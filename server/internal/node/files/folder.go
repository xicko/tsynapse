package files

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/node"
)

const (
	partPrefix     = ".tsynapse-"
	partSuffix     = ".part"
	downloadSuffix = ".download"
	largestFile    = 64 << 30
	reservedBytes  = 1 << 30
)

var (
	errNoFolder = errors.New("set TSYN_RECEIVE_DIR to the folder for received files")
	errAway     = errors.New("its folder for received files is not available")
	errNoRoom   = errors.New("it has no space for this file")
	errStorage  = errors.New("it could not write to its folder for received files")
	errDamaged  = errors.New("what arrived there does not match the hash of the file")
)

var refusals = []error{errNoRoom, errAway, errStorage, errDamaged, errInUse}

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
	path       string
	suffix     string
	measure    func(directory string) (diskspace.Space, error)
	flushEvery int64
	arriving   *atomic.Int64

	mutex    sync.Mutex
	promised int64
}

func openFolder(configured, suffix string) (*folder, error) {
	if strings.TrimSpace(configured) == "" {
		return nil, errNoFolder
	}
	path, err := node.ConfiguredDirectory(configured)
	if err != nil {
		return nil, fmt.Errorf("TSYN_RECEIVE_DIR: %w", err)
	}
	opened := &folder{path: path, suffix: suffix, measure: diskspace.Measure, flushEvery: flushEvery, arriving: new(atomic.Int64)}
	if err := opened.probe(); err != nil {
		return nil, fmt.Errorf("TSYN_RECEIVE_DIR: %w", err)
	}
	return opened, nil
}

func (f *folder) newPart() string {
	return partPrefix + rand.Text() + f.suffix
}

func (f *folder) probe() error {
	name := f.newPart()
	root, file, err := f.open(name, os.O_CREATE|os.O_EXCL, 0)
	if err != nil {
		return err
	}
	return errors.Join(file.Close(), root.Remove(name), root.Close())
}

func (f *folder) open(name string, how int, offset int64) (*os.Root, *os.File, error) {
	root, err := os.OpenRoot(f.path)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", errAway, err)
	}
	file, err := root.OpenFile(name, how|os.O_RDWR, contentMode)
	if err != nil {
		return nil, nil, errors.Join(storageError(err), root.Close())
	}
	if err := goTo(file, offset); err != nil {
		return nil, nil, errors.Join(storageError(err), file.Close(), root.Close())
	}
	return root, file, nil
}

func goTo(file *os.File, offset int64) error {
	reached, err := file.Seek(0, io.SeekEnd)
	if err != nil || reached == offset {
		return err
	}
	if err := file.Truncate(offset); err != nil {
		return err
	}
	_, err = file.Seek(offset, io.SeekStart)
	return err
}

func (f *folder) find(name string) (fs.FileInfo, error) {
	root, err := os.OpenRoot(f.path)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errAway, err)
	}
	defer root.Close()
	found, err := root.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errUnusable
	}
	if err != nil {
		return nil, storageError(err)
	}
	if !found.Mode().IsRegular() {
		return nil, errUnusable
	}
	return found, nil
}

func (f *folder) tidy(wanted map[string]bool) error {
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
		if !entry.Type().IsRegular() || !isPart(name) || !strings.HasSuffix(name, f.suffix) || wanted[name] {
			continue
		}
		if err := root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("remove an unfinished file: %w", err)
		}
	}
	return nil
}

func isPart(name string) bool {
	return strings.HasPrefix(name, partPrefix) && (strings.HasSuffix(name, partSuffix) || strings.HasSuffix(name, downloadSuffix))
}

func removePart(directory, name string) error {
	root, err := os.OpenRoot(directory)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func (f *folder) lacks(size int64) (int64, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.missing(size)
}

func (f *folder) missing(size int64) (int64, error) {
	measured, err := f.measure(f.path)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", errAway, err)
	}
	return max(0, size-(measured.Free-f.promised-reservedBytes)), nil
}

func (f *folder) promise(size int64) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	missing, err := f.missing(size)
	if err != nil {
		return err
	}
	if missing > 0 {
		return errNoRoom
	}
	f.promised += size
	return nil
}

func (f *folder) settle(size int64) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.promised -= size
}
