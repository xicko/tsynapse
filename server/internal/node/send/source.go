package send

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const longestName = 255

var (
	ErrChanged   = errors.New("the file changed while it was sent")
	ErrFolder    = errors.New("is a folder")
	ErrNotNormal = errors.New("is not a normal file")
	ErrBadName   = errors.New("give it another one with --name")
)

type source struct {
	file    *os.File
	name    string
	place   string
	size    int64
	written time.Time
	sum     string
}

func openSource(ctx context.Context, parcel Parcel, reading func(done, size int64)) (_ *source, err error) {
	path, name := parcel.Path, parcel.Name
	place, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("find %s: %w", path, err)
	}
	if name == "" {
		name = filepath.Base(place)
	}
	if err := checkName(name); err != nil {
		return nil, err
	}
	file, information, err := openNormal(parcel.Root, path)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, file.Close())
		}
	}()
	if parcel.seen != nil && !parcel.seen.fits(information) {
		return nil, ErrChanged
	}
	found := &source{file: file, name: name, place: place, size: information.Size(), written: information.ModTime()}
	if found.sum, err = found.hash(ctx, reading); err != nil {
		return nil, err
	}
	return found, found.check()
}

func Sum(ctx context.Context, parcel Parcel) (string, error) {
	source, err := openSource(ctx, parcel, func(int64, int64) {})
	if err != nil {
		return "", err
	}
	return source.sum, source.file.Close()
}

func Look(path string) (size int64, err error) {
	if err := checkName(filepath.Base(path)); err != nil {
		return 0, err
	}
	file, information, err := openNormal("", path)
	if err != nil {
		return 0, err
	}
	return information.Size(), file.Close()
}

func openNormal(root, path string) (_ *os.File, information os.FileInfo, err error) {
	place, err := filepath.Abs(path)
	if err != nil {
		return nil, nil, fmt.Errorf("find %s: %w", path, err)
	}
	if root == "" {
		if target, err := filepath.EvalSymlinks(place); err == nil {
			place = target
		}
		root = filepath.Dir(place)
	}
	inside, err := filepath.Rel(root, place)
	if err != nil {
		return nil, nil, err
	}
	if information, err = os.Stat(place); err != nil {
		return nil, nil, err
	}
	if err := checkKind(path, information); err != nil {
		return nil, nil, err
	}
	file, err := os.OpenInRoot(root, inside)
	if err != nil {
		return nil, nil, err
	}
	if information, err = file.Stat(); err == nil {
		err = checkKind(path, information)
	}
	if err != nil {
		return nil, nil, errors.Join(err, file.Close())
	}
	return file, information, nil
}

func checkKind(path string, information os.FileInfo) error {
	if information.IsDir() {
		return fmt.Errorf("%s %w", path, ErrFolder)
	}
	if !information.Mode().IsRegular() {
		return fmt.Errorf("%s %w. Send its content with: tsyn send --name file.txt - < %s", path, ErrNotNormal, path)
	}
	return nil
}

func checkName(name string) error {
	if !utf8.ValidString(name) || strings.ContainsRune(name, 0) {
		return fmt.Errorf("the name of the file is not plain text: %w", ErrBadName)
	}
	if utf8.RuneCountInString(name) > longestName {
		return fmt.Errorf("the name of the file is longer than %d characters: %w", longestName, ErrBadName)
	}
	return nil
}

func (s *source) hash(ctx context.Context, reading func(done, size int64)) (string, error) {
	digest := sha256.New()
	buffer := make([]byte, 1<<20)
	for done := int64(0); done < s.size; {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		count, err := s.file.ReadAt(buffer[:min(int64(len(buffer)), s.size-done)], done)
		digest.Write(buffer[:count])
		done += int64(count)
		if errors.Is(err, io.EOF) && done < s.size {
			return "", ErrChanged
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return "", fmt.Errorf("read %s: %w", s.place, err)
		}
		reading(done, s.size)
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func (s *source) check() error {
	information, err := s.file.Stat()
	if err != nil {
		return err
	}
	if information.Size() != s.size || !information.ModTime().Equal(s.written) {
		return ErrChanged
	}
	return nil
}

func (s *source) keyFor(parcel Parcel) string {
	parts := []string{s.place, s.name, strconv.FormatInt(s.size, 10), strconv.FormatInt(s.written.UnixNano(), 10), s.sum, parcel.Recipient.ID, parcel.Keep.String()}
	if parcel.Group != nil {
		parts = append(parts, parcel.Group.Key)
	}
	if parcel.Again {
		parts = append(parts, rand.Text())
	}
	if parcel.Request != "" {
		parts = append(parts, "request", parcel.Request)
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:])
}
