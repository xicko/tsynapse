package backup

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"

	"github.com/google/uuid"
)

const (
	stagingName = ".restore"
	folderMode  = 0o700
	compareSize = 1 << 20
)

type stagedFiles struct {
	folder     *os.Root
	names      []string
	replacing  []string
	unfinished []uuid.UUID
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

func stagedName(name string) string {
	return stagingName + "/" + name
}

func (s *stagedFiles) add(name string, content io.Reader) error {
	if err := writeFile(s.folder, stagedName(name), content); err != nil {
		return fmt.Errorf("restore a file: %w", err)
	}
	s.names = append(s.names, name)
	return nil
}

func (s *stagedFiles) forget(name string) (wasAdded bool, err error) {
	if index := slices.Index(s.names, name); index >= 0 {
		s.names = slices.Delete(s.names, index, index+1)
		wasAdded = true
	}
	if err := s.folder.Remove(stagedName(name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return wasAdded, fmt.Errorf("leave out a damaged file: %w", err)
	}
	return wasAdded, nil
}

func (s *stagedFiles) takeBack(ctx context.Context, content Content) (bool, error) {
	name, kept := content.storedName(), keptContent(content.SHA256)
	present, presentErr := s.folder.Stat(name)
	saved, savedErr := s.folder.Lstat(kept)
	hasSaved := savedErr == nil && isContent(saved, content)
	if presentErr == nil && isContent(present, content) {
		if hasSaved && os.SameFile(present, saved) {
			return true, nil
		}
		if isSame, err := matches(ctx, s.folder, name, content); isSame || err != nil {
			return isSame, err
		}
	}
	if !hasSaved {
		return false, nil
	}
	if isSame, err := matches(ctx, s.folder, kept, content); !isSame || err != nil {
		return false, err
	}
	if !errors.Is(presentErr, fs.ErrNotExist) || s.folder.Link(kept, stagedName(name)) != nil {
		if err := copyFile(ctx, s.folder, kept, stagedName(name)); err != nil {
			return true, err
		}
	}
	s.replacing = append(s.replacing, name)
	return true, nil
}

func (s *stagedFiles) publish(ctx context.Context) error {
	for _, name := range s.names {
		present, err := s.isPresent(ctx, name)
		if err != nil {
			return fmt.Errorf("compare a file with the backup: %w", err)
		}
		if !present {
			s.replacing = append(s.replacing, name)
		}
	}
	for _, name := range s.replacing {
		if err := s.folder.Rename(stagedName(name), name); err != nil {
			return fmt.Errorf("put a file in place: %w", err)
		}
	}
	for _, id := range s.unfinished {
		if err := s.separate(ctx, id); err != nil {
			return fmt.Errorf("separate an unfinished upload from its backup: %w", err)
		}
	}
	return nil
}

func (s *stagedFiles) separate(ctx context.Context, id uuid.UUID) error {
	present, err := s.folder.Lstat(id.String())
	if errors.Is(err, fs.ErrNotExist) || err == nil && !isShared(present) {
		return nil
	}
	if err != nil {
		return err
	}
	own := stagedName(id.String()) + partSuffix
	if err := copyFile(ctx, s.folder, id.String(), own); err != nil {
		return err
	}
	return s.folder.Rename(own, id.String())
}

func (s *stagedFiles) isPresent(ctx context.Context, name string) (bool, error) {
	present, err := s.folder.Open(name)
	if err != nil {
		return false, nil
	}
	defer func() { _ = present.Close() }()
	saved, err := s.folder.Open(stagedName(name))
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
		if read, _ := io.ReadFull(content, found[:count]); !bytes.Equal(expected[:count], found[:read]) {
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
