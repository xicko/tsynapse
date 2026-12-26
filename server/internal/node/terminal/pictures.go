package terminal

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	picturesKeptFor = 24 * time.Hour
	picturePrefix   = "picture-"
	pictureTime     = "2006-01-02-150405"
)

var (
	errNotAPicture   = nodelink.Errorf(nodelink.CodeInvalid, "only a PNG, JPEG, GIF or WebP picture can be pasted into a terminal")
	errPictureLarge  = nodelink.Errorf(nodelink.CodeInvalid, "a picture may have at most %d MB", nodelink.PictureLimit>>20)
	errPictureUnkept = nodelink.Errorf(nodelink.CodeInternal, "the computer could not store the picture")

	pictureEndings = map[string]string{"image/png": ".png", "image/jpeg": ".jpg", "image/gif": ".gif", "image/webp": ".webp"}

	plainPath = regexp.MustCompile(`^[\w@%+=:,./-]+$`)
)

func pastedPictures() (string, error) {
	caches, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("find the cache folder: %w", err)
	}
	return filepath.Join(caches, "tsynapse-node", "pasted-pictures"), nil
}

func (e *Executor) takePicture(ctx context.Context, stream *nodelink.Stream) (any, error) {
	arriving, err := nodelink.ReceiveBuild(ctx, stream)
	if err != nil {
		return nil, err
	}
	if arriving.Size > nodelink.PictureLimit {
		return nil, errPictureLarge
	}
	content, err := io.ReadAll(arriving)
	if err != nil {
		return nil, err
	}
	ending, isPicture := pictureEndings[http.DetectContentType(content)]
	if !isPicture {
		return nil, errNotAPicture
	}
	path, err := e.keepPicture(content, ending, time.Now())
	if err != nil {
		e.logger.Error("store a pasted picture", "error", err)
		return nil, errPictureUnkept
	}
	return nodelink.TerminalPictureKept{Text: quoted(path, runtime.GOOS)}, nil
}

func (e *Executor) keepPicture(content []byte, ending string, now time.Time) (path string, err error) {
	folder, err := e.pictures()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return "", fmt.Errorf("make the folder for pasted pictures: %w", err)
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return "", fmt.Errorf("open the folder for pasted pictures: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	if err := dropPictures(root, now.Add(-picturesKeptFor)); err != nil {
		e.logger.Warn("delete old pasted pictures", "error", err)
	}
	name := picturePrefix + now.Format(pictureTime) + "-" + uuid.NewString()[:8] + ending
	if err := root.WriteFile(name, content, 0o600); err != nil {
		return "", errors.Join(fmt.Errorf("write a pasted picture: %w", err), root.Remove(name))
	}
	return filepath.Join(folder, name), nil
}

func (e *Executor) sweepPictures(ctx context.Context) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		if err := e.dropOldPictures(time.Now()); err != nil {
			e.logger.Warn("delete old pasted pictures", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (e *Executor) dropOldPictures(now time.Time) (err error) {
	folder, err := e.pictures()
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(folder)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	return dropPictures(root, now.Add(-picturesKeptFor))
}

func dropPictures(root *os.Root, before time.Time) error {
	folder, err := root.Open(".")
	if err != nil {
		return err
	}
	entries, err := folder.ReadDir(-1)
	problems := []error{err, folder.Close()}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), picturePrefix) {
			continue
		}
		if about, err := entry.Info(); err != nil || about.ModTime().After(before) {
			continue
		}
		problems = append(problems, root.Remove(entry.Name()))
	}
	return errors.Join(problems...)
}

func quoted(path, system string) string {
	switch {
	case system == "windows":
		return `"` + path + `"`
	case plainPath.MatchString(path):
		return path
	default:
		return "'" + strings.ReplaceAll(path, "'", `'\''`) + "'"
	}
}
