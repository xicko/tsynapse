package installed

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
)

const Mode = 0o755

func IsSame(left, right string) bool {
	one, err := os.Stat(left)
	if err != nil {
		return false
	}
	other, err := os.Stat(right)
	return err == nil && os.SameFile(one, other)
}

func Copy(from, to string) (err error) {
	real, err := filepath.EvalSymlinks(from)
	if err != nil {
		return err
	}
	source, err := os.OpenInRoot(filepath.Dir(real), filepath.Base(real))
	if err != nil {
		return err
	}
	defer func() { _ = source.Close() }()
	if err := Remove(to); err != nil {
		return err
	}
	folder, err := os.OpenRoot(filepath.Dir(to))
	if err != nil {
		return err
	}
	defer func() { _ = folder.Close() }()
	target, err := folder.OpenFile(filepath.Base(to), os.O_CREATE|os.O_EXCL|os.O_WRONLY, Mode)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, target.Close()) }()
	if _, err := io.Copy(target, source); err != nil {
		return err
	}
	return target.Sync()
}

func Checksum(path string) (string, error) {
	file, err := os.OpenInRoot(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func Remove(path string) error {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove %s: %w", path, err)
	}
	return nil
}

func syncFolder(path string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	folder, err := os.OpenRoot(path)
	if err != nil {
		return err
	}
	defer func() { _ = folder.Close() }()
	opened, err := folder.Open(".")
	if err != nil {
		return err
	}
	return errors.Join(opened.Sync(), opened.Close())
}
