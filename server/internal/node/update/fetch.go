package update

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/xicko/tsynapse/server/internal/installed"
	"github.com/xicko/tsynapse/server/internal/release"
)

const (
	largestList = 2 << 20
	spareRoom   = 64 << 20
	listTimeout = 20 * time.Second
	silence     = time.Minute
)

type Hub interface {
	Programs(ctx context.Context) (*http.Response, error)
	Program(ctx context.Context, name, checksum string, offset int64) (*http.Response, error)
	Ready(ctx context.Context) error
}

type offer struct {
	release.Signed

	Keys []release.Signed `json:"keys"`
}

type noRoomError struct{ error }

func (e noRoomError) Unwrap() error {
	return e.error
}

func (u *Updater) askForRelease(ctx context.Context) (offered offer, err error) {
	ctx, cancel := context.WithTimeout(ctx, listTimeout)
	defer cancel()
	response, err := u.options.Hub.Programs(ctx)
	if err != nil {
		return offered, err
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if response.StatusCode != http.StatusOK {
		return offered, fmt.Errorf("the hub answered the question for its programs with %d", response.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, largestList)).Decode(&offered); err != nil {
		return offered, fmt.Errorf("read the programs of the hub: %w", err)
	}
	return offered, nil
}

func (u *Updater) fetch(ctx context.Context, program release.Program) error {
	place := u.options.Place
	part := place.Part(program.SHA256)
	for _, left := range place.Parts() {
		if left != part {
			_ = os.Remove(left)
		}
	}
	if err := u.download(ctx, program, part); err != nil {
		if errors.As(err, &noRoomError{}) {
			_ = os.Remove(part)
		}
		return err
	}
	sum, err := installed.Checksum(part)
	if err != nil {
		return err
	}
	if sum != program.SHA256 {
		return errors.Join(errors.New("the program from the hub is not the one that was signed"), installed.Remove(part))
	}
	if err := os.Rename(part, place.Next()); err != nil {
		return fmt.Errorf("keep the downloaded program: %w", err)
	}
	return nil
}

func (u *Updater) download(ctx context.Context, program release.Program, part string) (err error) {
	offset := sizeOf(part)
	if offset > program.SizeBytes {
		if err := installed.Remove(part); err != nil {
			return err
		}
		offset = 0
	}
	if offset == program.SizeBytes {
		return nil
	}
	free, err := u.free(u.options.Place.Folder())
	if err != nil {
		return err
	}
	if free < program.SizeBytes-offset+spareRoom {
		return noRoomError{errors.New("the disk of this computer is full")}
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	quiet := time.AfterFunc(silence, func() { cancel(errors.New("the download stands still")) })
	defer quiet.Stop()
	response, err := u.options.Hub.Program(ctx, program.Name, program.SHA256, offset)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	how := os.O_APPEND
	switch response.StatusCode {
	case http.StatusPartialContent:
	case http.StatusOK:
		how, offset = os.O_TRUNC, 0
	default:
		return fmt.Errorf("the hub answered the question for %s with %d", program.Name, response.StatusCode)
	}
	arriving := &movingReader{body: response.Body, moved: func() { quiet.Reset(silence) }}
	if err := appendTo(part, how, io.LimitReader(arriving, program.SizeBytes-offset)); err != nil {
		if arriving.failed != nil {
			return errors.Join(fmt.Errorf("download %s: %w", program.Name, err), context.Cause(ctx))
		}
		return noRoomError{fmt.Errorf("write the new program: %w", err)}
	}
	if size := sizeOf(part); size != program.SizeBytes {
		return fmt.Errorf("the download of %s broke off after %d of %d bytes", program.Name, size, program.SizeBytes)
	}
	return nil
}

func sizeOf(path string) int64 {
	information, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return information.Size()
}

func appendTo(path string, how int, content io.Reader) (err error) {
	folder, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer func() { _ = folder.Close() }()
	file, err := folder.OpenFile(filepath.Base(path), os.O_CREATE|os.O_WRONLY|how, installed.Mode)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	if _, err := io.Copy(file, content); err != nil {
		return err
	}
	return file.Sync()
}

type movingReader struct {
	body   io.Reader
	moved  func()
	failed error
}

func (r *movingReader) Read(room []byte) (int, error) {
	count, err := r.body.Read(room)
	if count > 0 {
		r.moved()
	}
	if err != nil && !errors.Is(err, io.EOF) {
		r.failed = err
	}
	return count, err
}
