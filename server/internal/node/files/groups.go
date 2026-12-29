package files

import (
	"crypto/rand"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/xicko/tsynapse/server/internal/filename"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	groupPrefix = "group/"
	folderMode  = 0o700
)

type placement struct {
	key    string
	name   string
	count  int
	folder string
}

func placementOf(senderID string, group *nodelink.FileGroup, folder string) *placement {
	if group == nil || group.Key == "" || group.Name == "" {
		return nil
	}
	return &placement{key: groupPrefix + transferKey(senderID, group.Key), name: group.Name, count: int(group.Count), folder: folder}
}

func (l *ledger) directoryFor(root *os.Root, place *placement) (string, error) {
	if place == nil {
		return "", nil
	}
	l.placing.Lock()
	defer l.placing.Unlock()
	directory, err := l.topOf(root, place)
	if err != nil || place.folder == "" {
		return directory, err
	}
	for part := range strings.SplitSeq(place.folder, "/") {
		if directory, err = enter(root, directory, part); err != nil {
			return "", err
		}
	}
	return directory, nil
}

func (l *ledger) topOf(root *os.Root, place *placement) (string, error) {
	l.mutex.Lock()
	known := l.records[place.key].Top
	l.mutex.Unlock()
	if known != "" {
		if err := root.Mkdir(known, folderMode); err == nil || isFolder(root, known) {
			return known, nil
		}
	}
	made, err := makeFolder(root, "", place.name, func(string) bool { return false })
	if err == nil {
		l.remember(record{Key: place.key, Top: made})
	}
	return made, err
}

func (l *ledger) topCalled(groupKey string) string {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	return l.records[groupKey].Top
}

func enter(root *os.Root, parent, name string) (string, error) {
	return makeFolder(root, parent, name, func(existing string) bool { return isFolder(root, existing) })
}

func makeFolder(root *os.Root, parent, name string, suits func(existing string) bool) (made string, failure error) {
	for _, wanted := range filename.Candidates(name) {
		for number := 1; number <= mostCopies+1; number++ {
			made = filepath.Join(parent, filename.NumberedFolder(wanted, number))
			if number > mostCopies {
				made = filepath.Join(parent, wanted+" "+rand.Text())
			}
			failure = root.Mkdir(made, folderMode)
			if failure == nil || errors.Is(failure, fs.ErrExist) && suits(made) {
				return made, nil
			}
			if !errors.Is(failure, fs.ErrExist) {
				break
			}
		}
	}
	return "", failure
}

func isFolder(root *os.Root, path string) bool {
	found, err := root.Lstat(path)
	return err == nil && found.IsDir()
}

func (l *ledger) arrivedIn(groupKey string) int {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	count := 0
	for _, entry := range l.records {
		if entry.Group == groupKey && entry.isStored() {
			count++
		}
	}
	return count
}
