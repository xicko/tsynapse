package backup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/diskspace"
)

const (
	leastCopyReserve = 2 << 30
	mostCopyReserve  = 5 << 30
	copyReserveShare = 20
)

var (
	ErrGone  = errors.New("the hub does not have this any more")
	errShort = errors.New("the hub stopped before the end")
)

type Source interface {
	Backup(ctx context.Context, name string, offset int64) (rest io.ReadCloser, length int64, err error)
	Content(ctx context.Context, checksum string, offset int64) (rest io.ReadCloser, length int64, err error)
}

type UnusableError struct {
	Checksums []string
}

func (e *UnusableError) Error() string {
	return fmt.Sprintf("%d files of this backup are damaged on the hub, so it was not copied", len(e.Checksums))
}

func OpenCopies(base string, hub uuid.UUID) (*Vault, error) {
	if err := os.MkdirAll(base, folderMode); err != nil {
		return nil, fmt.Errorf("create the folder of the copies: %w", err)
	}
	folder, err := os.OpenRoot(base)
	if err != nil {
		return nil, fmt.Errorf("open the folder of the copies: %w", err)
	}
	vault, err := openCopies(folder, hub.String())
	if err := errors.Join(err, folder.Close()); err != nil {
		return nil, err
	}
	space, err := vault.measure(vault.path)
	if err != nil {
		return nil, errors.Join(err, vault.Close())
	}
	vault.reserve = min(max(space.Total/copyReserveShare, leastCopyReserve), mostCopyReserve)
	return vault, nil
}

func openCopies(base *os.Root, name string) (*Vault, error) {
	if err := base.MkdirAll(filepath.Join(name, contentsFolder), folderMode); err != nil {
		return nil, fmt.Errorf("create the folder of the copies of a hub: %w", err)
	}
	folder, err := base.OpenRoot(name)
	if err != nil {
		return nil, fmt.Errorf("open the folder of the copies of a hub: %w", err)
	}
	return &Vault{folder: folder, path: filepath.Join(base.Name(), name), measure: diskspace.Measure}, nil
}

func (v *Vault) IsWhole(name string) (bool, error) {
	contents, err := v.contentsOf(name)
	if errors.Is(err, ErrUnknown) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	for _, content := range withoutPreviews(contents) {
		if !v.has(content) {
			return false, nil
		}
	}
	return true, nil
}

func (v *Vault) Copy(ctx context.Context, source Source, wanted Kept, now time.Time) error {
	if !IsName(wanted.Name) {
		return ErrUnknown
	}
	release, err := v.hold(ctx)
	if err != nil {
		return err
	}
	defer release()
	part := wanted.Name + partSuffix
	if err := v.removePartsExcept(part); err != nil {
		return err
	}
	err = v.copyInto(ctx, source, wanted, part, now)
	if errors.Is(err, ErrDamaged) {
		return errors.Join(err, removeIfThere(v.folder, part))
	}
	return err
}

func (v *Vault) copyInto(ctx context.Context, source Source, wanted Kept, part string, now time.Time) error {
	name := wanted.Name
	if _, err := v.folder.Lstat(name); errors.Is(err, fs.ErrNotExist) {
		name = part
		if err := v.makeRoom(ctx, wanted.Size+v.reserve, now); err != nil {
			return err
		}
		err := v.receive(ctx, part, wanted.Size, func(offset int64) (io.ReadCloser, int64, error) {
			return source.Backup(ctx, wanted.Name, offset)
		})
		if err != nil {
			return err
		}
	}
	missing, err := v.examine(ctx, name)
	if errors.Is(err, ErrDamaged) && name != part {
		return errors.Join(err, v.setAside(name))
	}
	if err != nil {
		return err
	}
	if err := v.copyContents(ctx, source, missing, now); err != nil {
		return err
	}
	if name != part {
		return nil
	}
	return v.publish(ctx, part, wanted.Name)
}

func (v *Vault) copyContents(ctx context.Context, source Source, missing []Content, now time.Time) error {
	if len(missing) == 0 {
		return nil
	}
	v.wanted = map[string]Content{}
	defer func() { v.wanted = nil }()
	var total int64
	for _, content := range missing {
		if _, repeated := v.wanted[content.SHA256]; !repeated {
			v.wanted[content.SHA256] = content
			total += content.Size - v.sizeOf(contentName(content.SHA256)+partSuffix)
		}
	}
	if err := v.makeRoom(ctx, total+v.reserve, now); err != nil {
		return err
	}
	var unusable []string
	for checksum, content := range v.wanted {
		isWhole, err := v.copyContent(ctx, source, content)
		if err != nil {
			return err
		}
		if !isWhole && !content.IsPreview {
			unusable = append(unusable, checksum)
		}
	}
	if len(unusable) > 0 {
		return &UnusableError{Checksums: unusable}
	}
	return syncFolder(v.folder, contentsFolder)
}

func (v *Vault) copyContent(ctx context.Context, source Source, content Content) (bool, error) {
	target := contentName(content.SHA256)
	part := target + partSuffix
	err := v.receive(ctx, part, content.Size, func(offset int64) (io.ReadCloser, int64, error) {
		return source.Content(ctx, content.SHA256, offset)
	})
	if errors.Is(err, ErrGone) {
		return false, removeIfThere(v.folder, part)
	}
	if err != nil {
		return false, err
	}
	isWhole, err := matches(ctx, v.folder, part, content)
	if err != nil {
		return false, err
	}
	if !isWhole {
		return false, removeIfThere(v.folder, part)
	}
	if err := v.folder.Rename(part, target); err != nil {
		return false, fmt.Errorf("keep a file: %w", err)
	}
	return true, nil
}

func (v *Vault) sizeOf(name string) int64 {
	information, err := v.folder.Lstat(name)
	if err != nil {
		return 0
	}
	return information.Size()
}

func (v *Vault) receive(ctx context.Context, part string, size int64, open func(offset int64) (io.ReadCloser, int64, error)) (err error) {
	received := v.sizeOf(part)
	if received > size {
		if err := removeIfThere(v.folder, part); err != nil {
			return err
		}
		received = 0
	}
	file, err := v.folder.OpenFile(part, os.O_CREATE|os.O_APPEND|os.O_WRONLY, entryMode)
	if err != nil {
		return fmt.Errorf("create a copy: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	if received < size {
		rest, length, err := open(received)
		if err != nil {
			return err
		}
		defer func() { _ = rest.Close() }()
		if length != size-received {
			return ErrGone
		}
		count, err := io.CopyN(&guardedWriter{vault: v, output: file}, untilCancelled{ctx, rest}, length)
		if errors.Is(err, io.EOF) {
			return errShort
		}
		if err != nil {
			return fmt.Errorf("copy from the hub after %d of %d bytes: %w", received+count, size, err)
		}
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("write a copy to disk: %w", err)
	}
	return nil
}
