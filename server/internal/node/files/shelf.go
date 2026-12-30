package files

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/filename"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	unnamedDevice = "phone"
	clocksDiffer  = 24 * time.Hour
	quicklyRead   = 64 << 20
)

var firstPlausible = time.Date(1980, 1, 2, 0, 0, 0, 0, time.UTC)

type shelf struct {
	path    []string
	takenAt time.Time
}

func pathOnShelf(wanted nodelink.FileShelf, device string, takenAt time.Time) []string {
	switch wanted.Kind {
	case nodelink.ShelfScreenshot:
		return []string{"Screenshots", device, takenAt.Format("2006-01")}
	case nodelink.ShelfCamera:
		folder := []string{"Photos", device}
		if filename.IsFolder(wanted.Folder) {
			folder = filename.Folder(wanted.Folder)
		}
		return append(folder, takenAt.Format("2006"), takenAt.Format("01"))
	default:
		return nil
	}
}

func shelfOf(wanted nodelink.FileExpect, now time.Time) *shelf {
	if wanted.Shelf == nil {
		return nil
	}
	device := wanted.SenderName
	if strings.TrimSpace(device) == "" {
		device = unnamedDevice
	}
	takenAt := wanted.Shelf.TakenAt
	if takenAt.Before(firstPlausible) || takenAt.After(now.Add(clocksDiffer)) {
		takenAt = now
	}
	path := pathOnShelf(*wanted.Shelf, device, takenAt.Local())
	if path == nil {
		return nil
	}
	return &shelf{path: path, takenAt: takenAt}
}

func (l *ledger) isOnShelf(wanted transfer, name string) bool {
	if wanted.shelf == nil {
		return false
	}
	root, err := os.OpenRoot(l.folder.path)
	if err != nil {
		return false
	}
	defer root.Close()
	directory := ""
	for _, folder := range wanted.shelf.path {
		directory = filepath.Join(directory, filename.Safe(folder))
	}
	for number := 1; number <= mostCopies; number++ {
		found := filepath.Join(directory, filename.Numbered(filename.Safe(name), number))
		details, err := root.Lstat(found)
		if err != nil {
			return false
		}
		if !details.Mode().IsRegular() || details.Size() != wanted.sizeBytes {
			continue
		}
		sum, err := sumOf(root, found)
		if err != nil {
			l.logger.Warn("compare a file with one that is there", "error", err)
		}
		if sum == wanted.sum {
			return true
		}
	}
	return false
}

func sumOf(root *os.Root, path string) (string, error) {
	file, err := root.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	digest := sha256.New()
	if _, err := io.CopyBuffer(digest, file, make([]byte, bufferSize)); err != nil {
		return "", err
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func (p *part) directory() (directory string, err error) {
	if p.shelf == nil {
		return p.ledger.directoryFor(p.root, p.place)
	}
	p.ledger.placing.Lock()
	defer p.ledger.placing.Unlock()
	for _, name := range p.shelf.path {
		if directory, err = enter(p.root, directory, name); err != nil {
			return "", err
		}
	}
	return directory, nil
}

func (p *part) keepTime() {
	if p.shelf == nil {
		return
	}
	if err := p.root.Chtimes(p.name, p.shelf.takenAt, p.shelf.takenAt); err != nil {
		p.ledger.logger.Warn("give a file the time it was taken", "error", err)
	}
}
