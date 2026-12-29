package ownerkey

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

const (
	WithoutChecks = "agent.without-checks"
	DangerousStep = "agent.dangerous-step"
)

const (
	newFolderMode = 0o750
	folderMode    = 0o755
	fileMode      = 0o644
	writableFlag  = 0o022
	largestFile   = 64 << 10
)

var (
	ErrNoPlace       = errors.New("this works on macOS and Linux only")
	ErrAdministrator = errors.New("this runs as an administrator, who could change the file")
	ErrWritable      = errors.New("somebody else than an administrator can change it")
	ErrNotAllowed    = errors.New("no key is allowed for this on this computer")
)

type Permit struct {
	Key []byte   `json:"key"`
	For []string `json:"for"`
}

type permits struct {
	Keys []Permit `json:"keys"`
}

type Found struct {
	Mode     fs.FileMode
	Owner    uint32
	Writable bool
}

type Place struct {
	File string
	User int
	Look func(path string) (Found, error)
}

func ThisComputer() (Place, error) {
	if systemPath == "" {
		return Place{}, ErrNoPlace
	}
	return Place{File: systemPath, User: os.Geteuid(), Look: look}, nil
}

func (p Place) KeysFor(action string) ([]PublicKey, error) {
	if p.User == 0 {
		return nil, ErrAdministrator
	}
	kept, err := p.trusted()
	if err != nil {
		return nil, err
	}
	return kept.keysFor(action)
}

func (p Place) IsOn(action string) bool {
	if p.User == 0 {
		return false
	}
	kept, err := p.read()
	if errors.Is(err, ErrNotAllowed) {
		return false
	}
	return err != nil || slices.ContainsFunc(kept.Keys, func(permit Permit) bool { return slices.Contains(permit.For, action) })
}

func (k permits) keysFor(action string) ([]PublicKey, error) {
	var keys []PublicKey
	for _, permit := range k.Keys {
		if !slices.Contains(permit.For, action) {
			continue
		}
		key, err := ParsePublicKey(permit.Key)
		if err != nil {
			return nil, fmt.Errorf("read the keys that are allowed: %w", err)
		}
		keys = append(keys, key)
	}
	if len(keys) == 0 {
		return nil, ErrNotAllowed
	}
	return keys, nil
}

func (p Place) trusted() (permits, error) {
	if err := p.checkOwners(); err != nil {
		return permits{}, err
	}
	return p.read()
}

func (p Place) checkOwners() error {
	for path := p.File; ; path = filepath.Dir(path) {
		found, err := p.Look(path)
		isMissing := errors.Is(err, fs.ErrNotExist)
		if err != nil && !isMissing {
			return fmt.Errorf("look at %s: %w", path, err)
		}
		isRight := found.Mode.IsDir()
		if path == p.File {
			isRight = found.Mode.IsRegular()
		}
		if !isMissing && (!isRight || found.Owner != 0 || found.Mode.Perm()&writableFlag != 0 || found.Writable) {
			return fmt.Errorf("%s: %w", path, ErrWritable)
		}
		if path == filepath.Dir(path) {
			return nil
		}
	}
}

func (p Place) read() (permits, error) {
	file, err := os.OpenInRoot(filepath.Dir(p.File), filepath.Base(p.File))
	if errors.Is(err, fs.ErrNotExist) {
		return permits{}, ErrNotAllowed
	}
	if err != nil {
		return permits{}, fmt.Errorf("open %s: %w", p.File, err)
	}
	defer func() { _ = file.Close() }()
	var kept permits
	if err := json.NewDecoder(io.LimitReader(file, largestFile)).Decode(&kept); err != nil {
		return permits{}, fmt.Errorf("read %s: %w", p.File, err)
	}
	return kept, nil
}
