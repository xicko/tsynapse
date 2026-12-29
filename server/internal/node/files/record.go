package files

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/filename"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	recordSuffix  = ".json"
	newerSuffix   = ".new"
	longestRecord = 64 << 10
	recordMode    = 0o600
	archiveMode   = 0o700

	arrivals  = "files"
	downloads = "downloads"

	keptDirect = 24 * time.Hour
	keptForHub = 7 * 24 * time.Hour
	remembered = 7 * 24 * time.Hour
	keptUntold = 30 * 24 * time.Hour
	keptGroups = 40 * 24 * time.Hour
)

type record struct {
	Key       string    `json:"key"`
	SHA256    string    `json:"sha256"`
	SizeBytes int64     `json:"sizeBytes"`
	Direct    bool      `json:"direct,omitempty"`
	Folder    string    `json:"folder"`
	Part      string    `json:"part,omitempty"`
	Offset    int64     `json:"offset,omitempty"`
	HashState []byte    `json:"hashState,omitempty"`
	ChangedAt time.Time `json:"changedAt,omitzero"`
	SavedAt   time.Time `json:"savedAt"`
	Group     string    `json:"group,omitempty"`
	Top       string    `json:"top,omitempty"`

	Untold *nodelink.FileReceived `json:"untold,omitempty"`

	To     *nodelink.ExplorerSpot `json:"to,omitempty"`
	Sender string                 `json:"sender,omitempty"`
	Wanted []string               `json:"wanted,omitempty"`
	At     string                 `json:"at,omitempty"`
	As     string                 `json:"as,omitempty"`
}

func (r record) describes(found fs.FileInfo) bool {
	return found.Size() == r.Offset && found.ModTime().Equal(r.ChangedAt)
}

func (r record) isStored() bool {
	return r.Part == ""
}

func (r record) isOver(now time.Time) bool {
	lifetime := remembered
	switch {
	case r.Top != "", len(r.Wanted) > 0:
		lifetime = keptGroups
	case r.Untold != nil:
		lifetime = keptUntold
	case r.isStored():
	case r.Direct:
		lifetime = keptDirect
	default:
		lifetime = keptForHub
	}
	return now.Sub(r.SavedAt) > lifetime
}

func (r record) isValid() bool {
	if r.Key == "" || r.Top != "" && filename.Safe(r.Top) != r.Top {
		return false
	}
	if (r.At != "" || len(r.Wanted) > 0) && r.To == nil || r.At != "" && !filepath.IsLocal(r.At) {
		return false
	}
	if r.isStored() {
		return true
	}
	return isPart(r.Part) && filepath.Base(r.Part) == r.Part && r.Offset > 0 && r.Offset <= r.SizeBytes
}

type archive struct {
	root *os.Root
}

func openArchive(path string) (archive, error) {
	if err := os.MkdirAll(path, archiveMode); err != nil {
		return archive{}, fmt.Errorf("create the folder for unfinished files: %w", err)
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return archive{}, fmt.Errorf("open the folder for unfinished files: %w", err)
	}
	return archive{root: root}, nil
}

func archiveCalled(name string) (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find the settings folder: %w", err)
	}
	return filepath.Join(base, "tsynapse", name), nil
}

func (a archive) load() ([]record, error) {
	if a.root == nil {
		return nil, nil
	}
	entries, err := fs.ReadDir(a.root.FS(), ".")
	if err != nil {
		return nil, fmt.Errorf("list the unfinished files: %w", err)
	}
	var records []record
	var problems []error
	for _, entry := range entries {
		read, err := a.read(entry.Name())
		if err == nil && entry.Name() == read.fileName() {
			records = append(records, read)
			continue
		}
		if err := a.root.Remove(entry.Name()); err != nil {
			problems = append(problems, fmt.Errorf("remove a state that cannot be read: %w", err))
		}
	}
	return records, errors.Join(problems...)
}

func (a archive) read(name string) (record, error) {
	if !strings.HasSuffix(name, recordSuffix) {
		return record{}, errUnusable
	}
	details, err := a.root.Lstat(name)
	if err != nil {
		return record{}, err
	}
	if !details.Mode().IsRegular() || details.Size() > longestRecord {
		return record{}, errUnusable
	}
	content, err := a.root.ReadFile(name)
	if err != nil {
		return record{}, err
	}
	var read record
	if err := json.Unmarshal(content, &read); err != nil {
		return record{}, err
	}
	if !read.isValid() {
		return record{}, errUnusable
	}
	return read, nil
}

func (a archive) save(entry record) error {
	if a.root == nil {
		return nil
	}
	content, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("encode the state of a file: %w", err)
	}
	name := entry.fileName()
	if err := a.write(name+newerSuffix, content); err != nil {
		return fmt.Errorf("write the state of a file: %w", err)
	}
	if err := a.root.Rename(name+newerSuffix, name); err != nil {
		return fmt.Errorf("replace the state of a file: %w", err)
	}
	return nil
}

func (a archive) write(name string, content []byte) error {
	file, err := a.root.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, recordMode)
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	if err == nil {
		err = file.Sync()
	}
	return errors.Join(err, file.Close())
}

func (a archive) remove(entry record) error {
	if a.root == nil {
		return nil
	}
	if err := a.root.Remove(entry.fileName()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove the state of a file: %w", err)
	}
	return nil
}

func (a archive) close() {
	if a.root != nil {
		_ = a.root.Close()
	}
}

func (r record) fileName() string {
	sum := sha256.Sum256([]byte(r.Folder + "\x00" + r.Key))
	return hex.EncodeToString(sum[:16]) + recordSuffix
}
