package backup

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"runtime"
)

func writeFile(folder *os.Root, name string, content io.Reader) (err error) {
	file, err := folder.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, entryMode)
	if err != nil {
		return fmt.Errorf("create a file: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	if _, err := io.Copy(file, content); err != nil {
		return fmt.Errorf("write a file: %w", err)
	}
	return file.Sync()
}

func copyFile(ctx context.Context, folder *os.Root, from, to string) error {
	source, err := folder.Open(from)
	if err != nil {
		return fmt.Errorf("open a file: %w", err)
	}
	defer func() { _ = source.Close() }()
	return writeFile(folder, to, untilCancelled{ctx, source})
}

func isContent(information fs.FileInfo, content Content) bool {
	return information.Mode().IsRegular() && information.Size() == content.Size
}

func matches(ctx context.Context, folder *os.Root, name string, content Content) (bool, error) {
	digest, size, err := digestIn(ctx, folder, name)
	if err != nil {
		return false, ctx.Err()
	}
	return size == content.Size && digest == content.SHA256, nil
}

func digestIn(ctx context.Context, folder *os.Root, name string) (string, int64, error) {
	file, err := folder.Open(name)
	if err != nil {
		return "", 0, fmt.Errorf("open a file: %w", err)
	}
	defer func() { _ = file.Close() }()
	digest := sha256.New()
	size, err := io.Copy(digest, untilCancelled{ctx, file})
	if err != nil {
		return "", 0, fmt.Errorf("read a file: %w", err)
	}
	return hex.EncodeToString(digest.Sum(nil)), size, nil
}

func syncFolder(folder *os.Root, name string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	opened, err := folder.Open(name)
	if err != nil {
		return fmt.Errorf("open the folder of the backups: %w", err)
	}
	if err := errors.Join(opened.Sync(), opened.Close()); err != nil {
		return fmt.Errorf("write the folder of the backups to disk: %w", err)
	}
	return nil
}
