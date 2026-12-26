package files

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"

	"github.com/google/uuid"
)

const (
	directoryMode = 0o700
	contentMode   = 0o600
)

var errContentLost = errors.New("the stored content is missing or too short")

type disk struct {
	directory string
}

func (d disk) open() (*os.Root, error) {
	if err := os.MkdirAll(d.directory, directoryMode); err != nil {
		return nil, fmt.Errorf("create the files directory: %w", err)
	}
	root, err := os.OpenRoot(d.directory)
	if err != nil {
		return nil, fmt.Errorf("open the files directory: %w", err)
	}
	return root, nil
}

func openContent(root *os.Root, id uuid.UUID) (*os.File, error) {
	file, err := root.Open(id.String())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errContentLost
	}
	if err != nil {
		return nil, fmt.Errorf("open the content: %w", err)
	}
	return file, nil
}

func resumeContent(root *os.Root, id uuid.UUID, offset int64) (*os.File, error) {
	file, err := root.OpenFile(id.String(), os.O_WRONLY, contentMode)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errContentLost
	}
	if err != nil {
		return nil, fmt.Errorf("open the content: %w", err)
	}
	if err := rewind(file, offset); err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return file, nil
}

func rewind(file *os.File, offset int64) error {
	information, err := file.Stat()
	if err != nil {
		return fmt.Errorf("measure the content: %w", err)
	}
	if information.Size() < offset {
		return errContentLost
	}
	if err := file.Truncate(offset); err != nil {
		return fmt.Errorf("drop unconfirmed content: %w", err)
	}
	if _, err := file.Seek(offset, io.SeekStart); err != nil {
		return fmt.Errorf("find the end of the content: %w", err)
	}
	return nil
}

func (d disk) remove(name string) error {
	root, err := d.open()
	if err != nil {
		return err
	}
	defer root.Close()
	return removeStored(root, name)
}

func createContent(root *os.Root, id uuid.UUID) error {
	file, err := root.OpenFile(id.String(), os.O_CREATE|os.O_EXCL|os.O_WRONLY, contentMode)
	if err != nil {
		return fmt.Errorf("create the content: %w", err)
	}
	return file.Close()
}

func removeContent(root *os.Root, id uuid.UUID) error {
	return removeStored(root, id.String())
}

func removeStored(root *os.Root, name string) error {
	if err := root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove the content: %w", err)
	}
	return nil
}

func storedIDs(root *os.Root) (contents, previews []uuid.UUID, err error) {
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return nil, nil, fmt.Errorf("list the files directory: %w", err)
	}
	for _, entry := range entries {
		name, isPreview := strings.CutSuffix(entry.Name(), previewSuffix)
		id, err := uuid.Parse(name)
		if err != nil || id.String() != name || !entry.Type().IsRegular() {
			continue
		}
		if isPreview {
			previews = append(previews, id)
		} else {
			contents = append(contents, id)
		}
	}
	return contents, previews, nil
}
