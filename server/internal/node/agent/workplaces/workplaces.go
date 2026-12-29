package workplaces

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	Claude = "claude"
	Codex  = "codex"

	ending     = ".jsonl"
	idLength   = 36
	readAtOnce = 256 << 10
)

var (
	errNotSearchable = errors.New("the name of this folder cannot be searched in conversations")

	searchable = regexp.MustCompile(`^[A-Za-z0-9 @+=,._-]+$`)
	partOfName = regexp.MustCompile(`^[A-Za-z0-9_-]|^\.[A-Za-z0-9_-]`)
)

type Place struct {
	Folder string
	Since  time.Time
}

type wanted struct {
	Place

	name []byte
}

type kind struct {
	folders []string
	idOf    func(inside string) string
	acts    func(line []byte, name wanted) bool
}

var kinds = map[string]kind{
	Claude: {folders: []string{"projects"}, idOf: idOfClaude, acts: claudeActs},
	Codex:  {folders: []string{"sessions", "archived_sessions"}, idOf: idOfCodex, acts: codexActs},
}

func IsSearchable(folder string) bool {
	return searchable.MatchString(filepath.Base(filepath.Dir(folder))) && searchable.MatchString(filepath.Base(folder))
}

func WorkedIn(ctx context.Context, homes map[string]string, places []Place) (map[string][]string, error) {
	searched := make([]wanted, 0, len(places))
	for _, place := range places {
		if !IsSearchable(place.Folder) {
			return nil, errNotSearchable
		}
		name := filepath.Base(filepath.Dir(place.Folder)) + "/" + filepath.Base(place.Folder)
		searched = append(searched, wanted{Place: place, name: []byte(name)})
	}
	found := map[string][]string{}
	for provider, home := range homes {
		known, isKnown := kinds[provider]
		if !isKnown {
			continue
		}
		for _, folder := range known.folders {
			if err := known.search(ctx, filepath.Join(home, folder), searched, found); err != nil {
				return nil, fmt.Errorf("search the conversations of %s: %w", provider, err)
			}
		}
	}
	return found, nil
}

func (k kind) search(ctx context.Context, folder string, searched []wanted, found map[string][]string) error {
	return filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if ctx.Err() != nil || !entry.Type().IsRegular() || !strings.HasSuffix(path, ending) {
			return ctx.Err()
		}
		inside, err := filepath.Rel(folder, path)
		if err != nil {
			return err
		}
		details, err := entry.Info()
		if err != nil {
			return err
		}
		id := k.idOf(filepath.ToSlash(inside))
		open := slices.DeleteFunc(slices.Clone(searched), func(one wanted) bool {
			return details.ModTime().Before(one.Since) || slices.Contains(found[one.Folder], id)
		})
		return k.read(ctx, path, open, func(folder string) { found[folder] = append(found[folder], id) })
	})
}

func (k kind) read(ctx context.Context, path string, open []wanted, take func(folder string)) (err error) {
	if len(open) == 0 {
		return nil
	}
	file, err := os.OpenInRoot(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	lines := bufio.NewReaderSize(file, readAtOnce)
	for len(open) > 0 {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		line, err := lines.ReadBytes('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		open = slices.DeleteFunc(open, func(one wanted) bool {
			isIn := one.isNamedIn(line) && k.acts(line, one)
			if isIn {
				take(one.Folder)
			}
			return isIn
		})
		if err != nil {
			return nil
		}
	}
	return nil
}

func (w wanted) isNamedIn(line []byte) bool {
	for {
		_, after, isThere := bytes.Cut(line, w.name)
		if !isThere {
			return false
		}
		if !partOfName.Match(after) {
			return true
		}
		line = after
	}
}

func idOfClaude(inside string) string {
	parts := strings.Split(inside, "/")
	return strings.TrimSuffix(parts[min(1, len(parts)-1)], ending)
}

func idOfCodex(inside string) string {
	name, _, _ := strings.Cut(strings.TrimSuffix(path.Base(inside), ending), "_")
	return name[max(0, len(name)-idLength):]
}

func claudeActs(line []byte, searched wanted) bool {
	var told struct {
		Type   string `json:"type"`
		Folder string `json:"cwd"`
	}
	return json.Unmarshal(line, &told) != nil || told.Type == "assistant" || searched.isNamedIn([]byte(told.Folder))
}

func codexActs(line []byte, _ wanted) bool {
	var told struct {
		Payload struct {
			Type string `json:"type"`
			Role string `json:"role"`
		} `json:"payload"`
	}
	if json.Unmarshal(line, &told) != nil {
		return true
	}
	isHeard := strings.HasSuffix(told.Payload.Type, "_output") || strings.HasSuffix(told.Payload.Type, "_end")
	return !isHeard && !slices.Contains([]string{"user", "developer", "system"}, told.Payload.Role)
}
