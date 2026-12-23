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
	ErrChanged = errors.New("the file changed while it was sent")
	errBadName = errors.New("give it another one with --name")
)

type source struct {
	file    *os.File
	name    string
	place   string
	size    int64
	written time.Time
	sum     string
}

func openSource(ctx context.Context, path, name string, reading func(done, size int64)) (_ *source, err error) {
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
	target, err := filepath.EvalSymlinks(place)
	if err != nil {
		target = place
	}
	file, err := os.OpenInRoot(filepath.Dir(target), filepath.Base(target))
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, file.Close())
		}
	}()
	information, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if information.IsDir() {
		return nil, fmt.Errorf("%s is a folder", path)
	}
	if !information.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a normal file. Send its content with: tsyn send --name file.txt - < %s", path, path)
	}
	found := &source{file: file, name: name, place: place, size: information.Size(), written: information.ModTime()}
	if found.sum, err = found.hash(ctx, reading); err != nil {
		return nil, err
	}
	return found, found.check()
}

func checkName(name string) error {
	if !utf8.ValidString(name) || strings.ContainsRune(name, 0) {
		return fmt.Errorf("the name of the file is not plain text: %w", errBadName)
	}
	if utf8.RuneCountInString(name) > longestName {
		return fmt.Errorf("the name of the file is longer than %d characters: %w", longestName, errBadName)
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
		parts = append(parts, parcel.Group.key)
	}
	if parcel.Again {
		parts = append(parts, rand.Text())
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:])
}
