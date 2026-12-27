package projects

import (
	"encoding/json"
	"io"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	manifestName  = "package.json"
	longestFile   = 1 << 20
	longestDoes   = 500
	DefaultRunner = "npm"
)

var (
	runners  = []string{"pnpm", "yarn", "bun", DefaultRunner}
	lockedBy = []struct{ file, runner string }{{"pnpm-lock.yaml", "pnpm"}, {"yarn.lock", "yarn"}, {"bun.lock", "bun"}, {"bun.lockb", "bun"}}
	byItself = []string{
		"preinstall", "install", "postinstall", "prepublish", "prepublishOnly", "publish", "postpublish", "prepare", "prepack", "pack",
		"postpack", "preversion", "version", "postversion", "dependencies",
	}
	plainName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_:./+-]{0,79}$`)
)

type Manifest struct {
	PackageManager string            `json:"packageManager"`
	Scripts        map[string]string `json:"scripts"`
}

func ReadManifest(root *os.Root) (project Manifest, isRead bool) {
	content := firstOf(root, manifestName)
	return project, content != nil && json.Unmarshal(content, &project) == nil
}

func (m Manifest) Runner(root *os.Root) string {
	if named, _, _ := strings.Cut(m.PackageManager, "@"); slices.Contains(runners, named) {
		return named
	}
	for _, lock := range lockedBy {
		if _, err := root.Lstat(lock.file); err == nil {
			return lock.runner
		}
	}
	return DefaultRunner
}

func (m Manifest) runsByItself(name string) bool {
	if slices.Contains(byItself, name) {
		return true
	}
	for _, hook := range []string{"pre", "post"} {
		if around, isHook := strings.CutPrefix(name, hook); isHook && m.Scripts[around] != "" {
			return true
		}
	}
	return false
}

func scripts(root *os.Root) group {
	project, isRead := ReadManifest(root)
	if !isRead {
		return group{}
	}
	found := group{program: project.Runner(root)}
	for _, name := range slices.Sorted(maps.Keys(project.Scripts)) {
		if plainName.MatchString(name) && !project.runsByItself(name) {
			found.tasks = append(found.tasks, nodelink.ProjectTask{Name: name, Line: found.program + " run " + name, Does: told(project.Scripts[name])})
		}
	}
	return found
}

func firstOf(root *os.Root, names ...string) []byte {
	for _, name := range names {
		if details, err := root.Stat(name); err != nil || !details.Mode().IsRegular() || details.Size() > longestFile {
			continue
		}
		file, err := root.Open(name)
		if err != nil {
			continue
		}
		content, err := io.ReadAll(io.LimitReader(file, longestFile))
		if file.Close() == nil && err == nil {
			return content
		}
	}
	return nil
}

func told(does string) string {
	shown := strings.Join(strings.FieldsFunc(does, func(letter rune) bool {
		return unicode.IsSpace(letter) || unicode.IsControl(letter) || unicode.Is(unicode.Cf, letter)
	}), " ")
	if len(shown) <= longestDoes {
		return shown
	}
	end := longestDoes
	for !utf8.RuneStart(shown[end]) {
		end--
	}
	return shown[:end]
}
