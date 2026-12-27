package send

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

var ErrOutside = errors.New("there is no such file in the folder")

type Contained struct {
	Bundle    Bundle
	Place     string
	SizeBytes int64
}

type seen struct {
	size    int64
	written time.Time
}

func (s seen) fits(information os.FileInfo) bool {
	return information.Size() == s.size && information.ModTime().Equal(s.written)
}

func PackWithin(root, path string, common Parcel) (_ Contained, err error) {
	root, inside, err := placeWithin(root, path)
	if err != nil {
		return Contained{}, err
	}
	folder, err := os.OpenRoot(root)
	if err != nil {
		return Contained{}, err
	}
	defer func() { err = errors.Join(err, folder.Close()) }()
	common.Root = root
	bundles, err := Pack([]string{filepath.Join(root, inside)}, common)
	if err != nil {
		return Contained{}, err
	}
	packed := Contained{Bundle: bundles[0], Place: filepath.ToSlash(inside)}
	if inside == "." {
		packed.Place = packed.Bundle.Name
	}
	for index := range packed.Bundle.Parcels {
		parcel := &packed.Bundle.Parcels[index]
		inside, err := filepath.Rel(root, parcel.Path)
		if err != nil {
			return Contained{}, err
		}
		information, err := folder.Stat(inside)
		if err != nil {
			return Contained{}, err
		}
		if !information.Mode().IsRegular() {
			return Contained{}, fmt.Errorf("%s %w", inside, ErrNotNormal)
		}
		parcel.seen = &seen{size: information.Size(), written: information.ModTime()}
		packed.SizeBytes += information.Size()
	}
	return packed, nil
}

func PackFileWithin(root, path string) (Contained, error) {
	resolved, inside, err := placeWithin(root, path)
	if err != nil {
		return Contained{}, err
	}
	information, err := os.Stat(filepath.Join(resolved, inside))
	if err != nil {
		return Contained{}, err
	}
	if err := checkKind(inside, information); err != nil {
		return Contained{}, err
	}
	packed, err := PackWithin(root, path, Parcel{})
	if err == nil && packed.Bundle.IsGroup() {
		err = ErrFolder
	}
	return packed, err
}

func placeWithin(root, path string) (resolved, inside string, err error) {
	resolved, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", "", err
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", "", ErrOutside
	}
	inside, err = filepath.Rel(resolved, target)
	if err != nil || !filepath.IsLocal(inside) {
		return "", "", ErrOutside
	}
	return resolved, inside, nil
}
