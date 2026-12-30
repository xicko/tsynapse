package archives

import (
	"io/fs"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/filename"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	deepest     = 200
	alwaysMine  = 0o600
	alwaysEnter = 0o700
	usualFolder = 0o755
	firstYear   = 1980
)

var drive = regexp.MustCompile(`^[A-Za-z]:`)

type Entry struct {
	name     string
	mode     fs.FileMode
	size     int64
	changed  time.Time
	children []*Entry
	order    int
	target   string
	problem  error
	isNamed  bool

	place
}

func (e *Entry) Name() string       { return e.name }
func (e *Entry) Size() int64        { return e.size }
func (e *Entry) Mode() fs.FileMode  { return e.mode }
func (e *Entry) ModTime() time.Time { return e.changed }
func (e *Entry) IsDir() bool        { return e.mode.IsDir() }
func (e *Entry) Sys() any           { return nil }
func (e *Entry) Children() []*Entry { return e.children }
func (e *Entry) Order() int         { return e.order }
func (e *Entry) Target() string     { return e.target }
func (e *Entry) isLink() bool       { return e.mode.Type() == fs.ModeSymlink }
func (e *Entry) takes(other *Entry) { e.mode, e.changed, e.isNamed = other.mode, other.changed, true }
func folderOf(full string) *Entry {
	return &Entry{name: path.Base(full), mode: fs.ModeDir | usualFolder}
}
func timeOf(told time.Time) time.Time {
	if told.Year() < firstYear {
		return time.Time{}
	}
	return told
}

func modeOf(mode fs.FileMode) fs.FileMode {
	if mode.IsDir() {
		return mode&(fs.ModeType|fs.ModePerm) | alwaysEnter
	}
	return mode&(fs.ModeType|fs.ModePerm) | alwaysMine
}

type tree struct {
	root    *Entry
	all     map[string]*Entry
	leftOut []LeftOut
	count   int
	letters int
}

func newTree() tree {
	return tree{root: folderOf("/"), all: map[string]*Entry{}}
}

func (t *tree) add(name string, one *Entry) error {
	t.count++
	t.letters += len(name) + len(one.target)
	if t.count > MostEntries || t.letters > mostLetters {
		return ErrLarge
	}
	full, err := inside(name)
	if err == nil && full != "" {
		err = t.put(full, one)
	}
	if err != nil {
		t.leftOut = append(t.leftOut, LeftOut{Name: name, Why: err})
	}
	if len(t.all) > MostEntries {
		return ErrLarge
	}
	return nil
}

func (t *tree) put(full string, one *Entry) error {
	above, err := t.folder(path.Dir(full))
	if err != nil {
		return err
	}
	one.name = path.Base(full)
	known, isThere := t.all[full]
	switch {
	case !isThere:
		t.attach(above, full, one)
	case known.IsDir() && one.IsDir() && !known.isNamed:
		known.takes(one)
	case known.IsDir() && one.IsDir():
	case known.IsDir() && one.isLink():
		return ErrLink
	case known.isLink() && one.IsDir():
		t.becomeFolder(full, known)
		known.takes(one)
	default:
		return ErrTwice
	}
	return nil
}

func (t *tree) attach(above *Entry, full string, one *Entry) {
	one.order, one.isNamed = len(t.all), true
	above.children = append(above.children, one)
	t.all[full] = one
}

func (t *tree) becomeFolder(full string, link *Entry) {
	t.leftOut = append(t.leftOut, LeftOut{Name: full, Why: ErrLink})
	*link = Entry{name: link.name, mode: fs.ModeDir | usualFolder, order: link.order}
}

func (t *tree) folder(full string) (*Entry, error) {
	if full == "." {
		return t.root, nil
	}
	known, isThere := t.all[full]
	switch {
	case isThere && known.IsDir():
		return known, nil
	case isThere && known.isLink():
		t.becomeFolder(full, known)
		return known, nil
	case isThere:
		return nil, ErrTwice
	}
	above, err := t.folder(path.Dir(full))
	if err != nil {
		return nil, err
	}
	made := folderOf(full)
	t.attach(above, full, made)
	made.isNamed = false
	return made, nil
}

func inside(name string) (string, error) {
	for strings.HasPrefix(name, "./") {
		name = name[len("./"):]
	}
	name = strings.TrimSuffix(name, "/")
	switch {
	case name == "" || name == ".":
		return "", nil
	case !filename.IsFolder(name) || strings.Contains(name, "\x00") || drive.MatchString(name):
		return "", ErrLeadsOut
	case len(name) > nodelink.LongestExplorerPath || strings.Count(name, "/") >= deepest:
		return "", ErrBadName
	}
	return name, nil
}
