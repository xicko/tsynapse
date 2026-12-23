package logfile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

const (
	fileMode       = 0o600
	limit          = 1 << 20
	previousSuffix = ".1"
)

type File struct {
	mutex  sync.Mutex
	folder *os.Root
	name   string
	file   *os.File
	size   int64
}

func Open(path string) (*File, error) {
	folder, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, fmt.Errorf("open the log folder: %w", err)
	}
	log := &File{folder: folder, name: filepath.Base(path)}
	if err := log.open(); err != nil {
		return nil, errors.Join(err, folder.Close())
	}
	return log, nil
}

func (f *File) open() error {
	file, err := f.folder.OpenFile(f.name, os.O_CREATE|os.O_APPEND|os.O_WRONLY, fileMode)
	if err != nil {
		return fmt.Errorf("open the log: %w", err)
	}
	information, err := file.Stat()
	if err != nil {
		return errors.Join(fmt.Errorf("measure the log: %w", err), file.Close())
	}
	f.file, f.size = file, information.Size()
	return nil
}

func (f *File) Write(entry []byte) (int, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if f.file != nil && f.size > 0 && f.size+int64(len(entry)) > limit {
		f.retire()
	}
	if f.file == nil {
		if err := f.open(); err != nil {
			return 0, err
		}
	}
	count, err := f.file.Write(entry)
	f.size += int64(count)
	return count, err
}

func (f *File) retire() {
	_ = f.file.Close()
	f.file = nil
	_ = f.folder.Rename(f.name, f.name+previousSuffix)
}

func (f *File) Close() error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if f.file == nil {
		return f.folder.Close()
	}
	return errors.Join(f.file.Close(), f.folder.Close())
}
