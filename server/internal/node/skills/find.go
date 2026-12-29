package skills

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/node/frontmatter"
)

const (
	fileName    = "SKILL.md"
	mostSkills  = 500
	mostKnown   = 1000
	fileLimit   = 64 << 10
	folderLimit = 128
	nameLimit   = 64
)

type Reason string

const (
	Unreadable    Reason = "unreadable"
	BadName       Reason = "name"
	NoDescription Reason = "no_description"
	OwnerOnly     Reason = "owner_only"
	Nested        Reason = "nested"
	Taken         Reason = "taken"
)

type Places struct {
	Own   string
	Known []string
}

func UsualPlaces() (Places, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Places{}, fmt.Errorf("find the home folder: %w", err)
	}
	places := PlacesIn(home)
	if claude := os.Getenv("CLAUDE_CONFIG_DIR"); filepath.IsAbs(claude) {
		places.Own = filepath.Join(claude, "skills")
	}
	if codex := os.Getenv("CODEX_HOME"); filepath.IsAbs(codex) {
		places.Known[0] = filepath.Join(codex, "skills")
	}
	if runtime.GOOS != "windows" {
		places.Known = append(places.Known, "/etc/codex/skills")
	}
	return places, nil
}

func PlacesIn(home string) Places {
	return Places{
		Own:   filepath.Join(home, ".claude", "skills"),
		Known: []string{filepath.Join(home, ".codex", "skills"), filepath.Join(home, ".agents", "skills")},
	}
}

type Skill struct {
	ID        string
	Name      string
	About     string
	Bytes     int64
	IsPartial bool
	Scripts   bool
	Hooks     bool
	Reason    Reason

	folder string
}

type Found struct {
	Skills   []Skill
	Complete bool

	known map[string]bool
}

func Find(ctx context.Context, places Places) (Found, error) {
	entries, err := os.ReadDir(places.Own)
	if errors.Is(err, fs.ErrNotExist) {
		return Found{Complete: true}, nil
	}
	if err != nil {
		return Found{}, fmt.Errorf("list the skills of the owner: %w", err)
	}
	found := Found{Complete: true, known: map[string]bool{}}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return Found{}, err
		}
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		skill, isSkill := look(filepath.Join(places.Own, entry.Name()), entry.Name())
		if !isSkill {
			continue
		}
		if len(found.Skills) == mostSkills {
			found.Complete = false
			break
		}
		found.Skills = append(found.Skills, skill)
	}
	for _, place := range places.Known {
		for _, name := range namesIn(ctx, place) {
			found.known[name] = true
		}
	}
	return found, ctx.Err()
}

func look(path, id string) (skill Skill, isSkill bool) {
	folder, err := filepath.EvalSymlinks(path)
	if err != nil {
		return Skill{}, false
	}
	content, err := readSkillFile(folder)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errNoFolder) {
		return Skill{}, false
	}
	skill = Skill{ID: id, Name: filepath.Base(folder), folder: folder}
	if err == nil {
		err = skill.describe(content)
	}
	if err != nil {
		skill.Reason = Unreadable
	}
	held := measure(folder)
	skill.Bytes, skill.IsPartial, skill.Scripts = held.bytes, held.isPartial, held.scripts
	switch {
	case skill.Reason != "":
	case !isPlain(id, folderLimit) || !isPlain(skill.Name, nameLimit):
		skill.Reason = BadName
	case skill.About == "":
		skill.Reason = NoDescription
	case held.nested:
		skill.Reason = Nested
	}
	return skill, true
}

func (s *Skill) describe(content []byte) error {
	front, err := frontmatter.Read[frontMatter](content)
	if err != nil {
		return err
	}
	if front.Name != "" {
		s.Name = string(front.Name)
	}
	s.About, s.Hooks = string(front.About), bool(front.Hooks)
	if front.OwnerOnly {
		s.Reason = OwnerOnly
	}
	return nil
}

var errNoFolder = errors.New("this is not a folder")

func readSkillFile(folder string) ([]byte, error) {
	if information, err := os.Stat(folder); err != nil || !information.IsDir() {
		return nil, errNoFolder
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	information, err := root.Lstat(fileName)
	if err != nil {
		return nil, err
	}
	if !information.Mode().IsRegular() {
		return nil, errors.New("the file of the skill is not a plain file")
	}
	file, err := root.Open(fileName)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	return io.ReadAll(io.LimitReader(file, fileLimit))
}

func isPlain(name string, longest int) bool {
	return name != "" && name != "." && name != ".." && utf8.ValidString(name) && utf8.RuneCountInString(name) <= longest &&
		!strings.ContainsAny(name, `/\`) && !strings.ContainsFunc(name, isHidden)
}

func isHidden(character rune) bool {
	return !unicode.IsPrint(character) || unicode.In(character, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
}

func namesIn(ctx context.Context, place string) []string {
	var names []string
	walk(place, knownEntries, func(path string, entry fs.DirEntry) bool {
		if entry.Name() == fileName && entry.Type().IsRegular() {
			folder, err := filepath.EvalSymlinks(filepath.Dir(path))
			if err != nil {
				return true
			}
			skill := Skill{Name: filepath.Base(folder)}
			if content, err := readSkillFile(folder); err == nil && skill.describe(content) == nil {
				names = append(names, skill.Name)
			}
		}
		return ctx.Err() == nil && len(names) < mostKnown
	})
	return slices.Compact(slices.Sorted(slices.Values(names)))
}
