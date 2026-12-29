package danger

import (
	"os"
	"path/filepath"
	"slices"
)

const patience = 20_000

type Kind string

const (
	BecomesRoot      Kind = "becomes_root"
	DeletesElsewhere Kind = "deletes_elsewhere"
	DropsWork        Kind = "drops_work"
	RewritesRemote   Kind = "rewrites_remote"
	DropsData        Kind = "drops_data"
	WritesDisk       Kind = "writes_disk"
	TurnsOff         Kind = "turns_off"
	Unreadable       Kind = "unreadable"
)

type Place struct {
	Folder    string
	Root      string
	Home      string
	Temporary []string
}

func In(command string, place Place) []Kind {
	place.Root = real(place.Root)
	place.Temporary = slices.Clone(place.Temporary)
	for index, folder := range place.Temporary {
		place.Temporary[index] = real(folder)
	}
	found := &findings{patience: patience}
	found.read(&reader{place: place, folder: place.Folder, found: found}, command)
	return found.kinds
}

type findings struct {
	kinds    []Kind
	patience int
}

func (f *findings) read(reader *reader, command string) {
	defer func() {
		if recover() != nil {
			f.add(Unreadable)
		}
	}()
	reader.text(command)
}

func (f *findings) wait(steps int) bool {
	f.patience -= steps
	if f.patience < 0 {
		f.add(Unreadable)
	}
	return f.patience >= 0
}

func (f *findings) add(kind Kind) {
	if !slices.Contains(f.kinds, kind) {
		f.kinds = append(f.kinds, kind)
	}
}

func real(path string) string {
	if path == "" {
		return ""
	}
	path = filepath.Clean(path)
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	if _, err := os.Lstat(path); err == nil || filepath.Dir(path) == path {
		return path
	}
	return filepath.Join(real(filepath.Dir(path)), filepath.Base(path))
}
