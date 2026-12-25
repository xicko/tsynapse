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
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	skillName    = "answer-me-with-html"
	pagesFolder  = "pages"
	ownerOnly    = 0o077
	fileAddress  = "file://"
	addressLimit = 2000
)

var (
	pageEndings  = []string{".html", ".htm"}
	windowsDrive = regexp.MustCompile(`^/[A-Za-z]:`)

	errNotAPage      = nodelink.Errorf(nodelink.CodeInvalid, "this is not an HTML page")
	errPageElsewhere = nodelink.Errorf(nodelink.CodeForbidden, "only a page in the folder of the session can be shown, or one of the skill "+skillName)
	errPageGone      = nodelink.Errorf(nodelink.CodeNotFound, "this page is no longer on the computer")
	errPageEmpty     = nodelink.Errorf(nodelink.CodeInvalid, "this page is empty")
	errPageLarge     = nodelink.Errorf(nodelink.CodeInvalid, "a page may have at most %d MB", nodelink.PageLimit>>20)
	errPageText      = nodelink.Errorf(nodelink.CodeInvalid, "a page has to be text in UTF-8")
)

func skillPages() []string {
	var folders []string
	if home, err := os.UserHomeDir(); err == nil {
		folders = append(folders, filepath.Join(home, "."+skillName, pagesFolder))
	}
	shared := filepath.Join(os.TempDir(), skillName)
	if user := os.Getuid(); user >= 0 {
		shared += "-" + strconv.Itoa(user)
	}
	if details, err := os.Lstat(shared); err == nil && details.IsDir() && details.Mode()&ownerOnly == 0 {
		folders = append(folders, filepath.Join(shared, pagesFolder))
	}
	return folders
}

func readPage(folders []string, address string) ([]byte, error) {
	named := pathsNamed(address)
	if len(named) == 0 {
		return nil, errNotAPage
	}
	var places []string
	for _, folder := range folders {
		if resolved, err := filepath.EvalSymlinks(folder); err == nil {
			places = append(places, resolved)
		}
	}
	refusal := errPageElsewhere
	for _, path := range named {
		content, err := readFrom(places, inFolder(folders, path))
		if err == nil {
			return content, nil
		}
		if !errors.As(err, &refusal) {
			return nil, err
		}
		if refusal != errPageGone {
			return nil, refusal
		}
	}
	return nil, refusal
}

func pathsNamed(address string) []string {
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
			if isPage(candidate) && !strings.ContainsRune(candidate, 0) && !slices.Contains(paths, candidate) {
				paths = append(paths, candidate)
			}
		}
	}
	return paths
}

func isPage(path string) bool {
	return slices.Contains(pageEndings, strings.ToLower(filepath.Ext(path)))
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

func readFrom(places []string, path string) ([]byte, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		resolved = whereItWas(path)
	}
	index := slices.IndexFunc(places, func(place string) bool { return contains(place, resolved) })
	switch {
	case index < 0:
		return nil, errPageElsewhere
	case errors.Is(err, fs.ErrNotExist):
		return nil, errPageGone
	case err != nil:
		return nil, fmt.Errorf("find a page: %w", withoutPath(err))
	case !isPage(resolved):
		return nil, errNotAPage
	}
	return readWithin(places[index], resolved)
}

func whereItWas(path string) string {
	folder, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return path
	}
	return filepath.Join(folder, filepath.Base(path))
}

func readWithin(place, path string) ([]byte, error) {
	name, err := filepath.Rel(place, path)
	if err != nil {
		return nil, errPageElsewhere
	}
	folder, err := os.OpenRoot(place)
	if err != nil {
		return nil, fmt.Errorf("open the folder of a page: %w", withoutPath(err))
	}
	defer func() { _ = folder.Close() }()
	details, err := folder.Stat(name)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, errPageGone
	case err != nil:
		return nil, errPageElsewhere
	case !details.Mode().IsRegular():
		return nil, errNotAPage
	case details.Size() > nodelink.PageLimit:
		return nil, errPageLarge
	}
	file, err := folder.Open(name)
	if err != nil {
		return nil, fmt.Errorf("open a page: %w", withoutPath(err))
	}
	defer func() { _ = file.Close() }()
	content, err := io.ReadAll(io.LimitReader(file, nodelink.PageLimit+1))
	if err != nil {
		return nil, fmt.Errorf("read a page: %w", withoutPath(err))
	}
	return content, checkPage(content)
}

func checkPage(content []byte) error {
	switch {
	case len(content) > nodelink.PageLimit:
		return errPageLarge
	case strings.TrimSpace(string(content[:min(len(content), 1024)])) == "":
		return errPageEmpty
	case !utf8.Valid(content):
		return errPageText
	default:
		return nil
	}
}
