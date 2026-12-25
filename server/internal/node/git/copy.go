package git

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"syscall"
)

func (p Program) CopyWorktree(ctx context.Context, directory, source string, wanted Worktree) (Worktree, error) {
	from, err := p.Locate(ctx, source)
	if err != nil {
		return Worktree{}, err
	}
	commit, err := p.headOf(ctx, from.Top)
	if err != nil {
		return Worktree{}, err
	}
	inside, err := p.prepare(from, directory)
	if err != nil {
		return Worktree{}, err
	}
	changed, err := inside.changedFiles(ctx, from, commit)
	if err != nil {
		return Worktree{}, err
	}
	place, err := p.Locate(ctx, wanted.Folder)
	if err != nil {
		return Worktree{}, err
	}
	made, err := p.addWorktreeAt(ctx, directory, place, commit, wanted)
	if err != nil {
		return Worktree{}, err
	}
	if err := copyFiles(ctx, from.Top, made.Path, changed); err != nil {
		return Worktree{}, errors.Join(err, p.RemoveWorktree(context.WithoutCancel(ctx), made, true))
	}
	return made, nil
}

func copyFiles(ctx context.Context, source, target string, names []string) error {
	from, err := os.OpenRoot(source)
	if err != nil {
		return fmt.Errorf("open a worktree: %w", err)
	}
	defer func() { _ = from.Close() }()
	to, err := os.OpenRoot(target)
	if err != nil {
		return fmt.Errorf("open a new worktree: %w", err)
	}
	defer func() { _ = to.Close() }()
	for _, name := range names {
		if err := makeRoom(from, to, name); err != nil {
			return fmt.Errorf("remove a file from a new worktree: %w", err)
		}
	}
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := copyFile(from, to, name); err != nil {
			return fmt.Errorf("copy a file to a new worktree: %w", err)
		}
	}
	return nil
}

func isAbsent(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
}

func makeRoom(from, to *os.Root, name string) error {
	name = filepath.FromSlash(path.Clean(name))
	there, err := to.Lstat(name)
	if isAbsent(err) {
		return nil
	}
	if err != nil {
		return err
	}
	here, err := from.Lstat(name)
	if err != nil && !isAbsent(err) {
		return err
	}
	if err == nil && here.IsDir() && there.IsDir() {
		return nil
	}
	return to.RemoveAll(name)
}

func copyFile(from, to *os.Root, name string) error {
	name = filepath.FromSlash(path.Clean(name))
	details, err := from.Lstat(name)
	if isAbsent(err) {
		return nil
	}
	if err != nil {
		return err
	}
	isLink := details.Mode()&fs.ModeSymlink != 0
	if !isLink && !details.Mode().IsRegular() {
		return nil
	}
	if err := to.MkdirAll(filepath.Dir(name), 0o750); err != nil {
		return err
	}
	if isLink {
		target, err := from.Readlink(name)
		if err != nil {
			return err
		}
		return to.Symlink(target, name)
	}
	source, err := from.Open(name)
	if err != nil {
		return err
	}
	defer func() { _ = source.Close() }()
	copied, err := to.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, details.Mode().Perm())
	if err != nil {
		return err
	}
	_, err = io.Copy(copied, source)
	return errors.Join(err, copied.Close())
}
