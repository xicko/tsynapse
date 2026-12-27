package agent

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	fileAddress  = "file://"
	addressLimit = 2000
)

var (
	windowsDrive = regexp.MustCompile(`^/[A-Za-z]:`)
	networkPlace = regexp.MustCompile(`(?i)^/(?:/|\?\?/|(?:system/volumes/data/)?(?:net|network|afs)/)`)
)

type showable struct {
	endings []string
	atMost  int64
	check   func(content []byte) error

	other     *nodelink.Error
	elsewhere *nodelink.Error
	gone      *nodelink.Error
	large     *nodelink.Error
}

func (s *showable) read(folders []string, address string) (content []byte, path string, err error) {
	named := s.pathsNamed(address)
	if len(named) == 0 {
		return nil, "", s.other
	}
	var places []string
	for _, folder := range folders {
		if resolved, err := filepath.EvalSymlinks(folder); err == nil {
			places = append(places, resolved)
		}
	}
	refusal := s.elsewhere
	for _, path := range named {
		if isOnNetwork(folders, path) {
			return nil, "", s.elsewhere
		}
		content, err := s.readFrom(places, inFolder(folders, path))
		if err == nil {
			return content, whereItIs(inFolder(folders, path)), nil
		}
		if !errors.As(err, &refusal) {
			return nil, "", err
		}
		if refusal != s.gone {
			return nil, "", refusal
		}
	}
	return nil, "", refusal
}

func (s *showable) pathsNamed(address string) []string {
	path, isURL := strings.CutPrefix(address, fileAddress)
	if isURL {
		path = strings.TrimPrefix(path, "localhost")
		if !strings.HasPrefix(path, "/") {
			return nil
		}
		if windowsDrive.MatchString(path) {
			path = path[1:]
		}
	}
	written := []string{path}
	if unescaped, err := url.PathUnescape(path); err == nil {
		written = append(written, unescaped)
	}
	var paths []string
	for _, path := range written {
		withoutPlace, _, _ := strings.Cut(path, "#")
		for _, candidate := range []string{path, withoutPlace} {
			if s.isNamed(candidate) && !strings.ContainsRune(candidate, 0) && !slices.Contains(paths, candidate) {
				paths = append(paths, candidate)
			}
		}
	}
	return paths
}

func (s *showable) isNamed(path string) bool {
	return slices.Contains(s.endings, strings.ToLower(filepath.Ext(path)))
}

func inFolder(folders []string, path string) string {
	path = filepath.FromSlash(path)
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(path, "~"+string(filepath.Separator)) {
		return filepath.Join(home, path[2:])
	}
	if filepath.IsAbs(path) || len(folders) == 0 {
		return filepath.Clean(path)
	}
	return filepath.Join(folders[0], path)
}

func isOnNetwork(folders []string, path string) bool {
	place := inFolder(folders, path)
	if home, err := os.UserHomeDir(); err == nil {
		folders = append(slices.Clone(folders), home)
	}
	isWithin := slices.ContainsFunc(folders, func(folder string) bool { return contains(folder, place) })
	if isWithin && (filepath.IsAbs(filepath.FromSlash(path)) || !isNetworkPlace(path)) {
		return false
	}
	return isNetworkPlace(path) || isNetworkPlace(place)
}

func isNetworkPlace(path string) bool {
	return networkPlace.MatchString(strings.ReplaceAll(path, `\`, "/"))
}

func (s *showable) readFrom(places []string, path string) ([]byte, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		resolved = whereItWas(path)
	}
	index := slices.IndexFunc(places, func(place string) bool { return contains(place, resolved) })
	switch {
	case index < 0:
		return nil, s.elsewhere
	case errors.Is(err, fs.ErrNotExist):
		return nil, s.gone
	case err != nil:
		return nil, fmt.Errorf("find a file to show: %w", withoutPath(err))
	case !s.isNamed(resolved):
		return nil, s.other
	}
	return s.readWithin(places[index], resolved)
}

func whereItIs(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}

func whereItWas(path string) string {
	folder, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return path
	}
	return filepath.Join(folder, filepath.Base(path))
}

func (s *showable) readWithin(place, path string) ([]byte, error) {
	name, err := filepath.Rel(place, path)
	if err != nil {
		return nil, s.elsewhere
	}
	folder, err := os.OpenRoot(place)
	if err != nil {
		return nil, fmt.Errorf("open the folder of a file to show: %w", withoutPath(err))
	}
	defer func() { _ = folder.Close() }()
	details, err := folder.Stat(name)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, s.gone
	case err != nil:
		return nil, s.elsewhere
	case !details.Mode().IsRegular():
		return nil, s.other
	case details.Size() > s.atMost:
		return nil, s.large
	}
	file, err := folder.Open(name)
	if err != nil {
		return nil, fmt.Errorf("open a file to show: %w", withoutPath(err))
	}
	defer func() { _ = file.Close() }()
	content, err := io.ReadAll(io.LimitReader(file, s.atMost+1))
	if err != nil {
		return nil, fmt.Errorf("read a file to show: %w", withoutPath(err))
	}
	if int64(len(content)) > s.atMost {
		return nil, s.large
	}
	return content, s.check(content)
}
