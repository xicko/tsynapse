package web

import (
	"archive/zip"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

const (
	folderOfPages = ".pages"
	packedPage    = ".zip"
	unfinished    = ".part"
	folderMode    = 0o700
	pageMode      = 0o600
)

type Release struct {
	Name    string
	BuiltAt int64
}

func (r Release) fileName() string {
	return fmt.Sprintf("%012d-%s%s", r.BuiltAt, r.Name, packedPage)
}

func Keep(folder string, own Release, page fs.FS) (before fs.FS, err error) {
	place := filepath.Join(folder, folderOfPages)
	if err := os.MkdirAll(place, folderMode); err != nil {
		return nil, fmt.Errorf("create the folder for pages: %w", err)
	}
	root, err := os.OpenRoot(place)
	if err != nil {
		return nil, fmt.Errorf("open the folder for pages: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return nil, fmt.Errorf("list the kept pages: %w", err)
	}
	name, earlier, isKept := own.fileName(), "", false
	for _, entry := range slices.Backward(entries) {
		switch {
		case entry.Name() == name:
			isKept = true
		case earlier == "" && entry.Name() < name && path.Ext(entry.Name()) == packedPage:
			earlier = entry.Name()
		default:
			err = errors.Join(err, root.RemoveAll(entry.Name()))
		}
	}
	if !isKept {
		err = errors.Join(err, pack(root, name, page))
	}
	if earlier == "" {
		return nil, err
	}
	before, problem := unpack(root, earlier)
	return before, errors.Join(err, problem)
}

func pack(root *os.Root, name string, page fs.FS) error {
	partial := strings.TrimSuffix(name, packedPage) + unfinished
	file, err := root.OpenFile(partial, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, pageMode)
	if err != nil {
		return fmt.Errorf("keep the page: %w", err)
	}
	packed := zip.NewWriter(file)
	if err := errors.Join(packed.AddFS(page), packed.Close(), file.Sync(), file.Close()); err != nil {
		return errors.Join(fmt.Errorf("keep the page: %w", err), root.Remove(partial))
	}
	if err := root.Rename(partial, name); err != nil {
		return fmt.Errorf("keep the page: %w", err)
	}
	return nil
}

func unpack(root *os.Root, name string) (fs.FS, error) {
	file, err := root.Open(name)
	if err != nil {
		return nil, fmt.Errorf("open the page of the version before: %w", err)
	}
	info, err := file.Stat()
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	page, err := zip.NewReader(file, info.Size())
	if err != nil {
		return nil, errors.Join(fmt.Errorf("read the page of the version before: %w", err), file.Close(), root.Remove(name))
	}
	return page, nil
}
