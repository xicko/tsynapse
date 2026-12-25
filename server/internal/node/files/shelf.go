package files

import (
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	unnamedDevice = "phone"
	monthFolder   = "2006-01"
	clocksDiffer  = 24 * time.Hour
)

var firstPlausible = time.Date(1980, 1, 2, 0, 0, 0, 0, time.UTC)

type shelf struct {
	path    []string
	takenAt time.Time
}

func topOfShelf(kind string) string {
	if kind == nodelink.ShelfScreenshot {
		return "Screenshots"
	}
	return ""
}

func shelfOf(wanted nodelink.FileExpect, now time.Time) *shelf {
	if wanted.Shelf == nil {
		return nil
	}
	top := topOfShelf(wanted.Shelf.Kind)
	if top == "" {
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
	return &shelf{path: []string{top, device, takenAt.Local().Format(monthFolder)}, takenAt: takenAt}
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
