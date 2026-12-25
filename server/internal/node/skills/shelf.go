package skills

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sync"
)

const (
	shelfFolder = "skills"
	nameBytes   = 8
)

var errNoShelf = errors.New("there is no folder for skills")

type Shelf struct {
	state *os.Root
	base  string
	link  func(target, name string) error

	mutex sync.Mutex
	lent  map[string]int
}

type Loan struct {
	Folders []string
	Return  func() error
}

func OpenShelf(state *os.Root, directory string) (*Shelf, error) {
	base, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return nil, fmt.Errorf("find the folder for skills: %w", err)
	}
	if err := state.RemoveAll(shelfFolder); err != nil {
		return nil, fmt.Errorf("clear the folder for skills: %w", err)
	}
	return &Shelf{state: state, base: base, link: state.Symlink, lent: map[string]int{}}, nil
}

func (s *Shelf) Lend(choices []Choice) (Loan, error) {
	if s == nil {
		return Loan{}, errNoShelf
	}
	var chosen []Choice
	for _, choice := range choices {
		if choice.On {
			chosen = append(chosen, choice)
		}
	}
	if len(chosen) == 0 {
		return Loan{Return: func() error { return nil }}, nil
	}
	name := path.Join(shelfFolder, nameFor(chosen))
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.lent[name] == 0 {
		if err := s.fill(name, chosen); err != nil {
			return Loan{}, errors.Join(err, s.state.RemoveAll(name))
		}
	}
	s.lent[name]++
	return Loan{
		Folders: []string{filepath.Join(s.base, filepath.FromSlash(name))},
		Return:  sync.OnceValue(func() error { return s.takeBack(name) }),
	}, nil
}

func nameFor(chosen []Choice) string {
	digest := sha256.New()
	for _, choice := range chosen {
		_, _ = fmt.Fprintf(digest, "%s\x00%s\x00", choice.ID, choice.folder)
	}
	return hex.EncodeToString(digest.Sum(nil)[:nameBytes])
}

func (s *Shelf) fill(name string, chosen []Choice) error {
	if err := s.state.RemoveAll(name); err != nil {
		return fmt.Errorf("clear a folder for skills: %w", err)
	}
	if err := s.state.MkdirAll(name, 0o700); err != nil {
		return fmt.Errorf("make a folder for skills: %w", err)
	}
	for _, choice := range chosen {
		if err := s.link(choice.folder, path.Join(name, choice.ID)); err != nil {
			return fmt.Errorf("link a skill: %w", err)
		}
	}
	return nil
}

func (s *Shelf) takeBack(name string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.lent[name]--
	if s.lent[name] > 0 {
		return nil
	}
	delete(s.lent, name)
	if err := s.state.RemoveAll(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove a folder for skills: %w", err)
	}
	return nil
}
