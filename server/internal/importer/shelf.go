package importer

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/diskspace"
)

const (
	markerName    = ".tsynapse"
	draftPrefix   = ".import-"
	contentMode   = 0o600
	reservedBytes = 1 << 30
)

var (
	errForeignFolder = errors.New("TSYN_FILES_DIR is not the files directory of this database: run the import on the computer of the hub, with the settings of the hub")
	errForeignOwner  = errors.New("TSYN_FILES_DIR belongs to another user: run the import as the user that runs the hub, or the hub cannot read the files")
	errTooLarge      = errors.New("the content is larger than the free space")
)

type shelf struct {
	directory string
	root      *os.Root
}

type content struct {
	size   int64
	sha256 [sha256.Size]byte
}

func openShelf(directory string, id uuid.UUID) (*shelf, error) {
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, fmt.Errorf("open TSYN_FILES_DIR: %w", err)
	}
	opened := &shelf{directory: directory, root: root}
	if err := opened.check(id); err != nil {
		return nil, errors.Join(err, root.Close())
	}
	return opened, nil
}

func (s *shelf) check(id uuid.UUID) error {
	marker, err := s.root.ReadFile(markerName)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("read the marker in TSYN_FILES_DIR: %w", err)
	}
	if strings.TrimSpace(string(marker)) != id.String() {
		return errForeignFolder
	}
	information, err := s.root.Stat(".")
	if err != nil {
		return fmt.Errorf("look at TSYN_FILES_DIR: %w", err)
	}
	if !isOwn(information) {
		return errForeignOwner
	}
	return nil
}

func (s *shelf) close() error {
	if s == nil {
		return nil
	}
	return s.root.Close()
}

func (s *shelf) room() (int64, error) {
	space, err := diskspace.Measure(s.directory)
	if err != nil {
		return 0, fmt.Errorf("measure TSYN_FILES_DIR: %w", err)
	}
	return space.Free - reservedBytes, nil
}

func (s *shelf) dropDrafts() error {
	entries, err := fs.ReadDir(s.root.FS(), ".")
	if err != nil {
		return fmt.Errorf("list TSYN_FILES_DIR: %w", err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), draftPrefix) {
			if err := s.drop(entry.Name()); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *shelf) drop(name string) error {
	if err := s.root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove a file from TSYN_FILES_DIR: %w", err)
	}
	return nil
}

func (s *shelf) draft(ctx context.Context, source io.Reader, limit int64) (name string, received content, err error) {
	name = draftPrefix + uuid.NewString()
	file, err := s.root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, contentMode)
	if err != nil {
		return "", content{}, fmt.Errorf("create a file in TSYN_FILES_DIR: %w", err)
	}
	received, err = readAll(ctx, file, source, limit)
	if err == nil {
		err = file.Sync()
	}
	err = errors.Join(err, file.Close())
	if err != nil {
		return "", content{}, errors.Join(err, s.drop(name))
	}
	return name, received, nil
}

func (s *shelf) link(draft string, id uuid.UUID) error {
	if err := s.root.Symlink(draft, id.String()); err != nil {
		return fmt.Errorf("make a link in TSYN_FILES_DIR: %w", err)
	}
	return s.syncDirectory()
}

func (s *shelf) links() (map[uuid.UUID]string, error) {
	entries, err := fs.ReadDir(s.root.FS(), ".")
	if err != nil {
		return nil, fmt.Errorf("list TSYN_FILES_DIR: %w", err)
	}
	drafts := map[uuid.UUID]string{}
	for _, entry := range entries {
		id, err := uuid.Parse(entry.Name())
		if err != nil || id.String() != entry.Name() || entry.Type() != fs.ModeSymlink {
			continue
		}
		target, err := s.root.Readlink(entry.Name())
		if err != nil {
			return nil, fmt.Errorf("read a link in TSYN_FILES_DIR: %w", err)
		}
		if strings.HasPrefix(target, draftPrefix) {
			drafts[id] = target
		}
	}
	return drafts, nil
}

func (s *shelf) place(draft string, id uuid.UUID) error {
	if err := s.root.Rename(draft, id.String()); err != nil {
		return fmt.Errorf("place a file in TSYN_FILES_DIR: %w", err)
	}
	return s.syncDirectory()
}

type unreadable struct {
	cause error
}

func (u unreadable) Error() string {
	return "the content stopped in the middle"
}

func (u unreadable) Unwrap() error {
	return u.cause
}

type watched struct {
	ctx    context.Context
	source io.Reader
}

func (w watched) Read(buffer []byte) (int, error) {
	if err := w.ctx.Err(); err != nil {
		return 0, err
	}
	count, err := w.source.Read(buffer)
	if err != nil && !errors.Is(err, io.EOF) {
		err = unreadable{cause: err}
	}
	return count, err
}

func readAll(ctx context.Context, target io.Writer, source io.Reader, limit int64) (content, error) {
	digest := sha256.New()
	size, err := io.Copy(io.MultiWriter(target, digest), io.LimitReader(watched{ctx: ctx, source: source}, max(limit, 0)+1))
	if err != nil {
		return content{}, err
	}
	if size > limit {
		return content{}, errTooLarge
	}
	received := content{size: size}
	digest.Sum(received.sha256[:0])
	return received, nil
}
