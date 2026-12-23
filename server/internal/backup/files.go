package backup

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/google/uuid"
)

const (
	stagingName = ".restore"
	folderMode  = 0o700
	compareSize = 1 << 20
)

type stagedFiles struct {
	folder *os.Root
	ids    []uuid.UUID
}

func stageFiles(directory string) (*stagedFiles, error) {
	if err := os.MkdirAll(directory, folderMode); err != nil {
		return nil, fmt.Errorf("create the files folder: %w", err)
	}
	folder, err := os.OpenRoot(directory)
	if err != nil {
		return nil, fmt.Errorf("open the files folder: %w", err)
	}
	staged := &stagedFiles{folder: folder}
	if err := errors.Join(folder.RemoveAll(stagingName), folder.Mkdir(stagingName, folderMode)); err != nil {
		staged.discard()
		return nil, fmt.Errorf("prepare the files folder: %w", err)
	}
	return staged, nil
}

func (s *stagedFiles) add(id uuid.UUID, content io.Reader) (err error) {
	file, err := s.folder.OpenFile(stagingName+"/"+id.String(), os.O_CREATE|os.O_EXCL|os.O_WRONLY, entryMode)
	if err != nil {
		return fmt.Errorf("create a file: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	if _, err := io.Copy(file, content); err != nil {
		return fmt.Errorf("restore a file: %w", err)
	}
	s.ids = append(s.ids, id)
	return file.Sync()
}

func (s *stagedFiles) publish(ctx context.Context) error {
	for _, id := range s.ids {
		present, err := s.isPresent(ctx, id)
		if err != nil {
			return fmt.Errorf("compare a file with the backup: %w", err)
		}
		if present {
			continue
		}
		if err := s.folder.Rename(stagingName+"/"+id.String(), id.String()); err != nil {
			return fmt.Errorf("put a file in place: %w", err)
		}
	}
	return nil
}

func (s *stagedFiles) isPresent(ctx context.Context, id uuid.UUID) (bool, error) {
	present, err := s.folder.Open(id.String())
	if err != nil {
		return false, nil
	}
	defer func() { _ = present.Close() }()
	saved, err := s.folder.Open(stagingName + "/" + id.String())
	if err != nil {
		return false, err
	}
	defer func() { _ = saved.Close() }()
	return startsWith(present, untilCancelled{ctx, saved})
}

func startsWith(content, start io.Reader) (bool, error) {
	expected, found := make([]byte, compareSize), make([]byte, compareSize)
	for {
		count, err := io.ReadFull(start, expected)
		if errors.Is(err, io.EOF) {
			return true, nil
		}
		if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
			return false, err
		}
		if _, err := io.ReadFull(content, found[:count]); err != nil || !bytes.Equal(expected[:count], found[:count]) {
			return false, nil
		}
	}
}

func (s *stagedFiles) mark(storeID uuid.UUID) error {
	if err := s.folder.WriteFile(stagingName+"/"+markerName, []byte(storeID.String()), entryMode); err != nil {
		return fmt.Errorf("mark the files folder: %w", err)
	}
	if err := s.folder.Rename(stagingName+"/"+markerName, markerName); err != nil {
		return fmt.Errorf("mark the files folder: %w", err)
	}
	return nil
}

func (s *stagedFiles) discard() {
	_ = s.folder.RemoveAll(stagingName)
	_ = s.folder.Close()
}
