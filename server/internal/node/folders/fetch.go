package folders

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/installed"
)

const (
	fetchTimeout  = 15 * time.Minute
	mostRedirects = 5
	spareRoom     = 1 << 30
	programMode   = 0o700
	unfinished    = ".new"
)

var (
	errOtherArchive = errors.New("what GitHub sent is not the Syncthing that tsynapse knows")
	errDiskFull     = errors.New("the disk of this computer is full")
)

type source struct {
	base   string
	client *http.Client
}

func github() source {
	return source{base: releases, client: &http.Client{Timeout: fetchTimeout, CheckRedirect: onlyEncrypted}}
}

func onlyEncrypted(next *http.Request, before []*http.Request) error {
	if next.URL.Scheme != "https" {
		return errors.New("the download leads to a connection that is not encrypted")
	}
	if len(before) >= mostRedirects {
		return errors.New("the download leads in circles")
	}
	return nil
}

func (s source) program(ctx context.Context, pin pinned, folder string) (path string, err error) {
	path = filepath.Join(folder, pin.file())
	if sum, err := installed.Checksum(path); err == nil && sum == pin.programSHA256 {
		return path, nil
	}
	space, err := diskspace.Measure(folder)
	if err == nil && space.Free < pin.programBytes+spareRoom {
		return "", errDiskFull
	}
	archive, err := s.fetch(ctx, pin)
	if err != nil {
		return "", err
	}
	if err := unpack(pin, archive, folder); err != nil {
		return "", err
	}
	return path, forgetOthers(folder, pin.file())
}

func (s source) fetch(ctx context.Context, pin pinned) (archive []byte, err error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, pin.address(s.base), http.NoBody)
	if err != nil {
		return nil, err
	}
	response, err := s.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("fetch Syncthing from GitHub: %w", err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub answered the question for Syncthing with %d", response.StatusCode)
	}
	archive, err = io.ReadAll(io.LimitReader(response.Body, pin.archiveBytes+1))
	if err != nil {
		return nil, fmt.Errorf("fetch Syncthing from GitHub: %w", err)
	}
	sum := sha256.Sum256(archive)
	if hex.EncodeToString(sum[:]) != pin.archiveSHA256 {
		return nil, errOtherArchive
	}
	return archive, nil
}

func unpack(pin pinned, archive []byte, folder string) (err error) {
	program, err := open(pin, archive)
	if err != nil {
		return fmt.Errorf("unpack Syncthing: %w", err)
	}
	defer func() { err = errors.Join(err, program.Close()) }()
	root, err := os.OpenRoot(folder)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	half := pin.file() + unfinished
	if err := write(root, half, io.LimitReader(program, pin.programBytes+1)); err != nil {
		return errors.Join(fmt.Errorf("unpack Syncthing: %w", err), root.Remove(half))
	}
	sum, err := installed.Checksum(filepath.Join(folder, half))
	if err == nil && sum != pin.programSHA256 {
		err = errOtherArchive
	}
	if err != nil {
		return errors.Join(err, root.Remove(half))
	}
	return root.Rename(half, pin.file())
}

func write(root *os.Root, name string, content io.Reader) (err error) {
	file, err := root.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, programMode)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	if _, err := io.Copy(file, content); err != nil {
		return err
	}
	return file.Sync()
}

func open(pin pinned, archive []byte) (io.ReadCloser, error) {
	if pin.isZip() {
		files, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
		if err != nil {
			return nil, err
		}
		return files.Open(pin.programInside())
	}
	plain, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, err
	}
	files := tar.NewReader(plain)
	for {
		header, err := files.Next()
		if err != nil {
			return nil, err
		}
		if header.Name == pin.programInside() && header.Typeflag == tar.TypeReg {
			return io.NopCloser(files), nil
		}
	}
}

func forgetOthers(folder, current string) error {
	found, err := filepath.Glob(filepath.Join(folder, "syncthing-*"))
	if err != nil {
		return err
	}
	for _, path := range found {
		if filepath.Base(path) != current {
			_ = os.Remove(path)
		}
	}
	return nil
}
