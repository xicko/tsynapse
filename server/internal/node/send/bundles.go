package send

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	mostInGroup   = 500
	mostSeparate  = 3
	standardInput = "-"
)

var leftBySystems = []string{".DS_Store", "Thumbs.db", "desktop.ini"}

type Group struct {
	Name  string
	Count int
	Key   string
}

type Bundle struct {
	Name    string
	Parcels []Parcel
	LeftOut int
}

func (b Bundle) IsGroup() bool {
	return b.Parcels[0].Group != nil
}

func Pack(paths []string, common Parcel) ([]Bundle, error) {
	var bundles []Bundle
	var loose []Parcel
	for _, path := range paths {
		information, err := os.Stat(path)
		if path == standardInput || err != nil || !information.IsDir() {
			parcel := common
			parcel.Path = path
			loose = append(loose, parcel)
			continue
		}
		folder, err := packFolder(path, common)
		if err != nil {
			return nil, err
		}
		bundles = append(bundles, folder)
	}
	if len(loose) > mostSeparate && !slices.ContainsFunc(loose, isStandardInput) {
		together, err := group(listedName(loose), loose, common)
		return append(bundles, together), err
	}
	for _, parcel := range loose {
		bundles = append(bundles, Bundle{Name: nameOf(parcel), Parcels: []Parcel{parcel}})
	}
	return bundles, nil
}

func isStandardInput(parcel Parcel) bool {
	return parcel.Path == standardInput
}

func nameOf(parcel Parcel) string {
	if parcel.Name != "" {
		return parcel.Name
	}
	return filepath.Base(parcel.Path)
}

func listedName(parcels []Parcel) string {
	more := fmt.Sprintf(" and %d more", len(parcels)-1)
	return shorten.First(nameOf(parcels[0]), longestName-utf8.RuneCountInString(more)) + more
}

func packFolder(path string, common Parcel) (Bundle, error) {
	place, err := filepath.Abs(path)
	if err != nil {
		return Bundle{}, fmt.Errorf("find %s: %w", path, err)
	}
	name := common.Name
	if name == "" {
		name = filepath.Base(place)
	}
	if place, err = filepath.EvalSymlinks(place); err != nil {
		return Bundle{}, fmt.Errorf("look into %s: %w", path, err)
	}
	var parcels []Parcel
	leftOut := 0
	err = filepath.WalkDir(place, func(found string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || slices.Contains(leftBySystems, entry.Name()) {
			return err
		}
		if !entry.Type().IsRegular() {
			leftOut++
			return nil
		}
		inside, err := filepath.Rel(place, filepath.Dir(found))
		if err != nil {
			return err
		}
		parcel := common
		parcel.Path, parcel.Name = found, ""
		if inside != "." {
			parcel.Folder = filepath.ToSlash(inside)
		}
		parcels = append(parcels, parcel)
		return nil
	})
	if err != nil {
		return Bundle{}, fmt.Errorf("look into %s: %w", path, err)
	}
	if len(parcels) == 0 {
		return Bundle{}, fmt.Errorf("there is no file in %s", path)
	}
	together, err := group(name, parcels, common)
	together.LeftOut = leftOut
	return together, err
}

func group(name string, parcels []Parcel, common Parcel) (Bundle, error) {
	if len(parcels) > mostInGroup {
		return Bundle{}, fmt.Errorf("%s has %d files, and at most %d can go together. Pack it into one file first, such as a zip", name, len(parcels), mostInGroup)
	}
	if err := checkName(name); err != nil {
		return Bundle{}, err
	}
	parts := []string{name, common.Recipient.ID, common.Keep.String()}
	for _, parcel := range parcels {
		place, err := filepath.Abs(parcel.Path)
		if err != nil {
			return Bundle{}, fmt.Errorf("find %s: %w", parcel.Path, err)
		}
		information, err := os.Stat(place)
		if err != nil {
			return Bundle{}, err
		}
		parts = append(parts, place, strconv.FormatInt(information.Size(), 10), strconv.FormatInt(information.ModTime().UnixNano(), 10))
	}
	if common.Again {
		parts = append(parts, rand.Text())
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	together := &Group{Name: name, Count: len(parcels), Key: hex.EncodeToString(sum[:])}
	for index := range parcels {
		parcels[index].Group = together
	}
	return Bundle{Name: name, Parcels: parcels}, nil
}

type membership struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Count  int    `json:"count"`
	Folder string `json:"folder,omitempty"`
}

func (p Parcel) membership() *membership {
	if p.Group == nil {
		return nil
	}
	return &membership{Key: p.Group.Key, Name: p.Group.Name, Count: p.Group.Count, Folder: p.Folder}
}

func (b Bundle) To(recipient Recipient) Bundle {
	addressed := Bundle{Name: b.Name, Parcels: slices.Clone(b.Parcels), LeftOut: b.LeftOut}
	var together *Group
	if b.IsGroup() {
		sum := sha256.Sum256([]byte(b.Parcels[0].Group.Key + "\x00" + recipient.ID))
		together = &Group{Name: b.Name, Count: len(b.Parcels), Key: hex.EncodeToString(sum[:])}
	}
	for index := range addressed.Parcels {
		addressed.Parcels[index].Recipient, addressed.Parcels[index].Group = recipient, together
	}
	return addressed
}

func (s *Sender) SendBundle(ctx context.Context, bundle Bundle, begin func(index int)) (Way, error) {
	recipientID := bundle.Parcels[0].Recipient.ID
	if len(bundle.Parcels) > 1 && recipientID != "" && s.fetchesStraight(ctx, recipientID) {
		return s.offerBundle(ctx, bundle, begin)
	}
	outcome := outcome{bundle: bundle, ways: map[Way]int{}}
	for index, parcel := range bundle.Parcels {
		begin(index)
		way, err := s.Send(ctx, parcel)
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if err := outcome.add(parcel, way, err); err != nil {
			return "", err
		}
	}
	return outcome.result()
}

type outcome struct {
	bundle   Bundle
	ways     map[Way]int
	problems []error
}

func (o *outcome) add(parcel Parcel, way Way, err error) error {
	if err == nil {
		o.ways[way]++
		return nil
	}
	err = fmt.Errorf("%s: %w", parcel.Path, err)
	if !isAboutTheFile(err) {
		return err
	}
	o.problems = append(o.problems, err)
	return nil
}

func (o *outcome) result() (Way, error) {
	total := len(o.bundle.Parcels)
	switch {
	case len(o.problems) > 0:
		return "", fmt.Errorf("%d of %d files of %s were not sent: %w", len(o.problems), total, o.bundle.Name, errors.Join(o.problems...))
	case o.ways[Earlier] == total:
		return Earlier, nil
	case o.ways[Through] > 0:
		return Through, nil
	default:
		return Direct, nil
	}
}

func isAboutTheFile(err error) bool {
	_, isPathError := errors.AsType[*fs.PathError](err)
	return isPathError || errors.Is(err, ErrChanged) || errors.Is(err, ErrBadName)
}
