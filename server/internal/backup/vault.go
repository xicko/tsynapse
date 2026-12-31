package backup

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/filelock"
)

const (
	vaultName      = ".backups"
	contentsFolder = "contents"
	lockName       = ".lock"
	partSuffix     = ".part"
	damagedSuffix  = ".damaged"

	nameTime      = "2006-01-02T150405Z"
	wrongClock    = 24 * time.Hour
	BeforeUpdate  = "before-update"
	BeforeRestore = "before-restore"

	looks = 20
)

var (
	ErrUnknown  = errors.New("there is no backup with this name")
	errReplaced = errors.New("backups come and go too fast to count them")

	nameShape   = regexp.MustCompile(`^tsynapse-(\d{4}-\d{2}-\d{2}T\d{6}Z)(?:-([a-z]+(?:-[a-z]+)*))?\.tar$`)
	reasonShape = regexp.MustCompile(`^([a-z]+(-[a-z]+)*)?$`)
)

type Kept struct {
	Name      string
	Reason    string
	CreatedAt time.Time
	Size      int64
}

type Vault struct {
	folder  *os.Root
	path    string
	reserve int64
	wanted  map[string]Content
	measure func(directory string) (diskspace.Space, error)
}

func HubVault(filesDir string) string {
	return filepath.Join(filesDir, vaultName)
}

func keptContent(checksum string) string {
	return vaultName + "/" + contentName(checksum)
}

func contentName(checksum string) string {
	return contentsFolder + "/" + checksum
}

func OpenVault(directory string) (*Vault, error) {
	if err := os.MkdirAll(filepath.Join(directory, contentsFolder), folderMode); err != nil {
		return nil, fmt.Errorf("create the folder of the backups: %w", err)
	}
	folder, err := os.OpenRoot(directory)
	if err != nil {
		return nil, fmt.Errorf("open the folder of the backups: %w", err)
	}
	return &Vault{folder: folder, path: directory, reserve: reservedBytes, measure: diskspace.Measure}, nil
}

func (v *Vault) Close() error {
	return v.folder.Close()
}

func (v *Vault) hold(ctx context.Context) (release func(), err error) {
	file, err := v.folder.OpenFile(lockName, os.O_CREATE|os.O_RDWR, entryMode)
	if err != nil {
		return nil, fmt.Errorf("open the lock of the backups: %w", err)
	}
	if err := filelock.Wait(ctx, file); err != nil {
		return nil, errors.Join(fmt.Errorf("wait for another backup: %w", err), file.Close())
	}
	return func() {
		filelock.Release(file)
		_ = file.Close()
	}, nil
}

func nameOf(at time.Time, reason string) string {
	if reason != "" {
		reason = "-" + reason
	}
	return "tsynapse-" + at.UTC().Format(nameTime) + reason + ".tar"
}

func describeName(name string) (Kept, bool) {
	parts := nameShape.FindStringSubmatch(name)
	if parts == nil {
		return Kept{}, false
	}
	at, err := time.Parse(nameTime, parts[1])
	return Kept{Name: name, Reason: parts[2], CreatedAt: at}, err == nil
}

func IsName(name string) bool {
	_, isBackup := describeName(name)
	return isBackup
}

func (v *Vault) List(now time.Time) ([]Kept, error) {
	kept, err := v.look()
	for range looks {
		if !errors.Is(err, errReplaced) {
			break
		}
		kept, err = v.look()
	}
	if err != nil {
		return nil, fmt.Errorf("list the backups: %w", err)
	}
	slices.SortFunc(kept, func(a, b Kept) int {
		if order := b.orderAt(now).Compare(a.orderAt(now)); order != 0 {
			return order
		}
		return strings.Compare(b.Name, a.Name)
	})
	return kept, nil
}

func (v *Vault) look() ([]Kept, error) {
	names, err := v.names()
	if err != nil {
		return nil, err
	}
	var kept []Kept
	for _, name := range names {
		described, isBackup := describeName(name)
		if !isBackup {
			continue
		}
		information, err := v.folder.Lstat(name)
		if errors.Is(err, fs.ErrNotExist) {
			return nil, errReplaced
		}
		if err != nil {
			return nil, err
		}
		if !information.Mode().IsRegular() {
			continue
		}
		described.Size = information.Size()
		kept = append(kept, described)
	}
	return kept, nil
}

func (v *Vault) names() ([]string, error) {
	folder, err := v.folder.Open(".")
	if err != nil {
		return nil, err
	}
	defer folder.Close()
	return folder.Readdirnames(-1)
}

func (k Kept) orderAt(now time.Time) time.Time {
	if k.CreatedAt.After(now.Add(wrongClock)) {
		return time.Time{}
	}
	return k.CreatedAt
}

func (v *Vault) Open(name string) (*os.File, error) {
	if !IsName(name) {
		return nil, ErrUnknown
	}
	return v.open(name)
}

func (v *Vault) OpenContent(checksum string) (*os.File, error) {
	if !isChecksum(checksum) {
		return nil, ErrUnknown
	}
	return v.open(contentName(checksum))
}

func (v *Vault) open(name string) (*os.File, error) {
	file, err := v.folder.Open(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrUnknown
	}
	if err != nil {
		return nil, fmt.Errorf("open a backup: %w", err)
	}
	return file, nil
}

func (v *Vault) has(content Content) bool {
	information, err := v.folder.Lstat(contentName(content.SHA256))
	return err == nil && isContent(information, content)
}

func (v *Vault) contentsOf(name string) ([]Content, error) {
	file, err := v.open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	archive, described, err := openArchive(file)
	if err != nil {
		return nil, err
	}
	next, list, err := archive.next()
	if err != nil {
		return nil, err
	}
	if next != contentsName {
		return nil, fmt.Errorf("%w: it has no list of files", ErrDamaged)
	}
	return readContents(described, list)
}
