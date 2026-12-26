package simulated

import (
	"archive/zip"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	buildName  = "app.apk"
	partName   = "app.part"
	libraries  = "lib/"
	openFolder = 0o755
	openFile   = 0o644
)

var processorNames = map[string]string{"amd64": "x86_64", "arm64": "arm64-v8a"}

func checkProcessor(path, processor string) error {
	packed, err := zip.OpenReader(path)
	if err != nil {
		return nodelink.Errorf(nodelink.CodeInvalid, "this file is not an APK")
	}
	defer func() { _ = packed.Close() }()
	var built []string
	for _, part := range packed.File {
		if inside, isLibrary := strings.CutPrefix(part.Name, libraries); isLibrary {
			if name, _, isDeeper := strings.Cut(inside, "/"); isDeeper && !slices.Contains(built, name) {
				built = append(built, name)
			}
		}
	}
	if len(built) == 0 || slices.Contains(built, processor) {
		return nil
	}
	return nodelink.Errorf(nodelink.CodeInvalid, "the build has libraries only for %s, and a simulated phone on this computer needs %s. With React Native, build with -PreactNativeArchitectures=%s", strings.Join(built, ", "), processor, processor)
}

func (p *Phones) keep(phoneID string, write func(file *os.File) error) (folder string, err error) {
	folder = filepath.Join(p.folder, phoneID)
	if err := errors.Join(os.MkdirAll(p.folder, 0o700), os.RemoveAll(filepath.Join(folder, partName)), os.MkdirAll(folder, 0o700)); err != nil {
		return "", fmt.Errorf("make a folder for a build: %w", err)
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return "", fmt.Errorf("keep a build: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	file, err := root.Create(partName)
	if err != nil {
		return "", fmt.Errorf("keep a build: %w", err)
	}
	if err := errors.Join(write(file), file.Close()); err != nil {
		return "", err
	}
	if err := checkProcessor(filepath.Join(folder, partName), processorNames[runtime.GOARCH]); err != nil {
		return "", errors.Join(err, root.Remove(partName))
	}
	return folder, errors.Join(root.Chmod(".", openFolder), root.Chmod(partName, openFile), root.Rename(partName, buildName))
}
