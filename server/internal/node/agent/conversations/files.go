package conversations

import (
	"cmp"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	suffix         = ".jsonl"
	codexPrefix    = "rollout-"
	codexMoment    = "2006-01-02T15-04-05-"
	codexNames     = "session_index.jsonl"
	mostNamesBytes = 32 << 20
)

type kept struct {
	provider  string
	id        string
	path      string
	name      string
	size      int64
	changedAt time.Time
}

func claudeFiles(home string) ([]kept, error) {
	projects, err := os.ReadDir(filepath.Join(home, "projects"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	var found []kept
	for _, project := range projects {
		folder := filepath.Join(home, "projects", project.Name())
		entries, _ := os.ReadDir(folder)
		for _, entry := range entries {
			if id, isConversation := strings.CutSuffix(entry.Name(), suffix); isConversation {
				found = add(found, kept{id: id, path: filepath.Join(folder, entry.Name())}, entry)
			}
		}
	}
	return found, err
}

func codexFiles(home string) ([]kept, error) {
	names := codexNamesIn(home)
	var found []kept
	for _, folder := range []string{"sessions", "archived_sessions"} {
		err := filepath.WalkDir(filepath.Join(home, folder), func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return skipped(entry, err)
			}
			if id, isConversation := codexID(entry.Name()); isConversation {
				found = add(found, kept{id: id, path: path, name: names[id]}, entry)
			}
			return nil
		})
		if err != nil {
			return found, err
		}
	}
	return found, nil
}

func skipped(entry fs.DirEntry, err error) error {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case entry != nil && entry.IsDir():
		return fs.SkipDir
	default:
		return err
	}
}

func codexID(file string) (string, bool) {
	name, isConversation := strings.CutSuffix(file, suffix)
	name, isRollout := strings.CutPrefix(name, codexPrefix)
	if !isConversation || !isRollout || len(name) <= len(codexMoment) {
		return "", false
	}
	id, _, _ := strings.Cut(name[len(codexMoment):], "_")
	return id, true
}

func codexNamesIn(home string) map[string]string {
	names := map[string]string{}
	file, err := os.OpenInRoot(home, codexNames)
	if err != nil {
		return names
	}
	defer func() { _ = file.Close() }()
	content, err := io.ReadAll(io.LimitReader(file, mostNamesBytes))
	if err != nil {
		return names
	}
	for line := range strings.Lines(string(content)) {
		var named struct {
			ID   string `json:"id"`
			Name string `json:"thread_name"`
		}
		if json.Unmarshal([]byte(line), &named) == nil {
			names[named.ID] = named.Name
		}
	}
	return names
}

func add(found []kept, file kept, entry fs.DirEntry) []kept {
	told, err := entry.Info()
	if err != nil || !told.Mode().IsRegular() || told.Size() == 0 {
		return found
	}
	file.size, file.changedAt = told.Size(), told.ModTime()
	return append(found, file)
}

func newestFirst(files []kept) []kept {
	slices.SortFunc(files, func(one, other kept) int {
		return cmp.Or(other.changedAt.Compare(one.changedAt), cmp.Compare(one.path, other.path))
	})
	seen := map[string]bool{}
	return slices.DeleteFunc(files, func(file kept) bool {
		isKnown := seen[file.provider+file.id]
		seen[file.provider+file.id] = true
		return isKnown
	})
}
