package seat

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/xicko/tsynapse/server/internal/filelock"
)

const (
	holderFile  = "node.holder"
	holderLimit = 4 << 10

	folderMode = 0o700
	fileMode   = 0o600
)

type lock struct {
	file *os.File
}

func (l *lock) release() {
	if l == nil {
		return
	}
	filelock.Release(l.file)
	_ = l.file.Close()
}

func (s *Seat) try(name string) (*lock, error) {
	folder, err := s.open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = folder.Close() }()
	file, err := folder.OpenFile(name, os.O_CREATE|os.O_RDWR, fileMode)
	if err != nil {
		return nil, fmt.Errorf("open the lock of the node: %w", err)
	}
	if err := filelock.Try(file); err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return &lock{file: file}, nil
}

func (s *Seat) open() (*os.Root, error) {
	if err := os.MkdirAll(s.folder, folderMode); err != nil {
		return nil, fmt.Errorf("create the settings folder: %w", err)
	}
	folder, err := os.OpenRoot(s.folder)
	if err != nil {
		return nil, fmt.Errorf("open the settings folder: %w", err)
	}
	return folder, nil
}

func (s *Seat) introduce() error {
	folder, err := s.open()
	if err != nil {
		return err
	}
	defer func() { _ = folder.Close() }()
	content, err := json.Marshal(s.self)
	if err != nil {
		return err
	}
	return folder.WriteFile(holderFile, content, fileMode)
}

func (s *Seat) holder() Holder {
	folder, err := s.open()
	if err != nil {
		return Holder{}
	}
	defer func() { _ = folder.Close() }()
	file, err := folder.Open(holderFile)
	if err != nil {
		return Holder{}
	}
	defer func() { _ = file.Close() }()
	var holder Holder
	if json.NewDecoder(io.LimitReader(file, holderLimit)).Decode(&holder) != nil {
		return Holder{}
	}
	return holder
}
